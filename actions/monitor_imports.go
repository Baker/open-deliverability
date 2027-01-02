package actions

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const MaxImportAddresses = 65536

const (
	ImportKindIP     = "ip"
	ImportKindDomain = "domain"

	ImportDraft     = "draft"
	ImportQueued    = "queued"
	ImportRunning   = "running"
	ImportCompleted = "completed"
	ImportFailed    = "failed"

	RowReady    = "ready"
	RowError    = "error"
	RowImported = "imported"
	RowSkipped  = "skipped"

	CategoryInvalidAddress   = "invalid_address"
	CategoryInvalidRange     = "invalid_range"
	CategoryRangeTooLarge    = "range_too_large"
	CategoryInvalidDomain    = "invalid_domain"
	CategoryDuplicateInFile  = "duplicate_in_file"
	CategoryAlreadyMonitored = "already_monitored"
	CategoryUnreadableRow    = "unreadable_row"
)

var ErrImportTooLarge = errors.New("import expands past the address limit")

type ParsedImport struct {
	Rows    []ParsedImportRow
	Ready   int
	Skipped int
}

type ParsedImportRow struct {
	SourceLine    int
	RawValue      string
	Canonical     string
	Label         string
	Status        string
	ErrorCategory string
	ErrorMessage  string
}

func ParseIPImport(r io.Reader, existing []string) (ParsedImport, error) {
	known := map[string]struct{}{}
	for _, address := range existing {
		known[canonicalExistingIP(address)] = struct{}{}
	}
	return parseImport(r, ImportKindIP, known)
}

func ParseDomainImport(r io.Reader, existing []string) (ParsedImport, error) {
	known := map[string]struct{}{}
	for _, domain := range existing {
		known[canonicalExistingDomain(domain)] = struct{}{}
	}
	return parseImport(r, ImportKindDomain, known)
}

func parseImport(r io.Reader, kind string, known map[string]struct{}) (ParsedImport, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	var parsed ParsedImport
	seen := map[string]struct{}{}
	expanded := 0
	line := 0
	headerChecked := false

	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			parsed.Rows = append(parsed.Rows, errorRow(line, "", CategoryUnreadableRow, "This row could not be read."))
			parsed.Skipped++
			continue
		}
		if blankRecord(record) {
			continue
		}
		if !headerChecked {
			headerChecked = true
			if importHeader(record) {
				continue
			}
		}

		raw := strings.TrimSpace(record[0])
		raw = strings.TrimPrefix(raw, "\ufeff")
		label := ""
		if len(record) > 1 {
			label = strings.ToLower(strings.TrimSpace(record[1]))
			if utf8.RuneCountInString(label) > 255 {
				label = string([]rune(label)[:255])
			}
		}
		if raw == "" {
			parsed.Rows = append(parsed.Rows, errorRow(line, raw, CategoryUnreadableRow, "This row has no value."))
			parsed.Skipped++
			continue
		}

		values, category, message := classifyImportValue(kind, raw)
		if category != "" {
			parsed.Rows = append(parsed.Rows, ParsedImportRow{
				SourceLine:    line,
				RawValue:      raw,
				Label:         label,
				Status:        RowError,
				ErrorCategory: category,
				ErrorMessage:  message,
			})
			parsed.Skipped++
			continue
		}

		for _, canonical := range values {
			expanded++
			if expanded > MaxImportAddresses {
				return ParsedImport{}, ErrImportTooLarge
			}
			row := ParsedImportRow{
				SourceLine: line,
				RawValue:   raw,
				Canonical:  canonical,
				Label:      label,
				Status:     RowReady,
			}
			if _, dup := seen[canonical]; dup {
				row.Status = RowSkipped
				row.ErrorCategory = CategoryDuplicateInFile
				row.ErrorMessage = "This value appears more than once in the file."
				parsed.Skipped++
			} else if _, exists := known[canonical]; exists {
				seen[canonical] = struct{}{}
				row.Status = RowSkipped
				row.ErrorCategory = CategoryAlreadyMonitored
				row.ErrorMessage = "This value is already monitored."
				parsed.Skipped++
			} else {
				seen[canonical] = struct{}{}
				parsed.Ready++
			}
			parsed.Rows = append(parsed.Rows, row)
		}
	}
	return parsed, nil
}

func DisplayImportValue(kind, raw, canonical string) string {
	if kind == ImportKindDomain {
		if canonical != "" {
			return canonical
		}
		if domain, err := NormalizeImportDomain(raw); err == nil {
			return domain
		}
		return raw
	}
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")
	if strings.Contains(value, "/") {
		prefix, err := netip.ParsePrefix(value)
		if err == nil {
			return prefix.Masked().String()
		}
	}
	if canonical != "" {
		return canonical
	}
	addr, err := netip.ParseAddr(value)
	if err == nil && addr.Zone() == "" {
		return addr.Unmap().String()
	}
	return raw
}

func classifyImportValue(kind, raw string) ([]string, string, string) {
	if kind == ImportKindDomain {
		domain, err := NormalizeImportDomain(raw)
		if err != nil {
			return nil, CategoryInvalidDomain, "This is not a valid domain."
		}
		return []string{domain}, "", ""
	}
	return classifyIPValue(raw)
}

func classifyIPValue(raw string) ([]string, string, string) {
	value := strings.TrimSpace(raw)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")
	if strings.Contains(value, "/") {
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			return nil, CategoryInvalidRange, "This is not a valid IP range."
		}
		prefix = prefix.Masked()
		size, ok := prefixSize(prefix)
		if !ok || size > MaxImportAddresses {
			return nil, CategoryRangeTooLarge, "This range is larger than 65,536 addresses."
		}
		addrs := make([]string, 0, size)
		for addr := prefix.Addr(); prefix.Contains(addr); addr = addr.Next() {
			addrs = append(addrs, addr.Unmap().String())
		}
		return addrs, "", ""
	}
	addr, err := netip.ParseAddr(value)
	if err != nil || addr.Zone() != "" {
		return nil, CategoryInvalidAddress, "This is not a valid IP address."
	}
	return []string{addr.Unmap().String()}, "", ""
}

func prefixSize(prefix netip.Prefix) (int, bool) {
	bits := prefix.Addr().BitLen() - prefix.Bits()
	if bits < 0 || bits > 16 {
		return 0, false
	}
	return 1 << bits, true
}

func NormalizeImportDomain(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	value = strings.Trim(value, ".")
	if value == "" {
		return "", errors.New("empty domain")
	}
	host, err := domainHost(value)
	if err != nil {
		return "", err
	}
	host = strings.Trim(strings.ToLower(host), ".")
	ascii, err := idna.Lookup.ToASCII(host)
	if err != nil {
		return "", err
	}
	ascii = strings.ToLower(ascii)
	if !validImportHostname(ascii) {
		return "", errors.New("invalid hostname")
	}
	suffix, icann := publicsuffix.PublicSuffix(ascii)
	if suffix == "" || suffix == ascii {
		return "", errors.New("missing registrable domain")
	}
	if !icann && !strings.Contains(suffix, ".") {
		return "", errors.New("unknown tld")
	}
	if _, err := publicsuffix.EffectiveTLDPlusOne(ascii); err != nil {
		return "", err
	}
	return ascii, nil
}

func domainHost(value string) (string, error) {
	candidate := value
	lower := strings.ToLower(candidate)
	switch {
	case strings.HasPrefix(lower, "//"):
		candidate = "https:" + candidate
	case !strings.Contains(candidate, "://") && (strings.Contains(candidate, "/") || strings.Contains(candidate, "?") || strings.Contains(candidate, "#")):
		candidate = "https://" + candidate
	}
	if strings.Contains(candidate, "://") {
		parsed, err := url.Parse(candidate)
		if err != nil {
			return "", err
		}
		host := parsed.Hostname()
		if host == "" {
			return "", errors.New("missing host")
		}
		return host, nil
	}
	if host, _, err := net.SplitHostPort(candidate); err == nil {
		return host, nil
	}
	return candidate, nil
}

func validImportHostname(host string) bool {
	if host == "" || len(host) > 253 || strings.Contains(host, "..") {
		return false
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
				return false
			}
		}
	}
	return true
}

func canonicalExistingIP(address string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(address))
	if err != nil {
		return strings.TrimSpace(address)
	}
	return addr.Unmap().String()
}

func canonicalExistingDomain(domain string) string {
	normalized, err := NormalizeImportDomain(domain)
	if err != nil {
		return strings.ToLower(strings.Trim(strings.TrimSpace(domain), "."))
	}
	return normalized
}

func blankRecord(record []string) bool {
	for _, field := range record {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}

func importHeader(record []string) bool {
	if len(record) == 0 {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(strings.TrimPrefix(record[0], "\ufeff"))) {
	case "address", "ip", "domain", "target", "hostname":
		return true
	default:
		return false
	}
}

func errorRow(line int, raw, category, message string) ParsedImportRow {
	return ParsedImportRow{
		SourceLine:    line,
		RawValue:      raw,
		Status:        RowError,
		ErrorCategory: category,
		ErrorMessage:  message,
	}
}

const MaxDraftImportsPerTeam = 20

const importRunLease = 30 * time.Minute

var ErrTooManyDraftImports = errors.New("too many draft imports")

func SaveMonitorImport(ctx context.Context, teamID, userID int64, kind, filename string, parsed ParsedImport) (models.MonitorImport, error) {
	imp := models.MonitorImport{
		TeamID:   teamID,
		UserID:   userID,
		Kind:     kind,
		Filename: filename,
		Status:   ImportDraft,
		GroupIDs: db.NewJSON([]int64{}),
		Ready:    parsed.Ready,
		Skipped:  parsed.Skipped,
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		drafts, err := model.Query[models.MonitorImport]().
			WhereEq("team_id", teamID).
			WhereEq("kind", kind).
			WhereEq("status", ImportDraft).
			Count(ctx)
		if err != nil {
			return err
		}
		if drafts >= MaxDraftImportsPerTeam {
			return ErrTooManyDraftImports
		}
		if err := model.Create(ctx, &imp); err != nil {
			return err
		}
		now := date.Now(ctx)
		rows := make([]db.Values, 0, len(parsed.Rows))
		for _, row := range parsed.Rows {
			values := db.Values{
				"monitor_import_id": imp.ID,
				"source_line":       row.SourceLine,
				"raw_value":         row.RawValue,
				"canonical":         row.Canonical,
				"label":             row.Label,
				"group_id":          nil,
				"status":            row.Status,
				"error_category":    nil,
				"error_message":     nil,
				"created_at":        now,
				"updated_at":        now,
			}
			if row.ErrorCategory != "" {
				values["error_category"] = row.ErrorCategory
				values["error_message"] = row.ErrorMessage
			}
			rows = append(rows, values)
		}
		for start := 0; start < len(rows); start += 100 {
			end := start + 100
			if end > len(rows) {
				end = len(rows)
			}
			if err := db.Table("monitor_import_rows").Insert(ctx, rows[start:end]...); err != nil {
				return err
			}
		}
		return nil
	})
	return imp, err
}

func RecountMonitorImport(ctx context.Context, imp *models.MonitorImport) error {
	ready, err := model.Query[models.MonitorImportRow]().WhereEq("monitor_import_id", imp.ID).WhereEq("status", RowReady).Count(ctx)
	if err != nil {
		return err
	}
	skipped, err := model.Query[models.MonitorImportRow]().
		WhereEq("monitor_import_id", imp.ID).
		WhereIn("status", []string{RowError, RowSkipped}).
		Count(ctx)
	if err != nil {
		return err
	}
	imp.Ready = int(ready)
	imp.Skipped = int(skipped)
	_, err = db.Table("monitor_imports").WhereEq("id", imp.ID).Update(ctx, db.Values{
		"ready":      imp.Ready,
		"skipped":    imp.Skipped,
		"updated_at": date.Now(ctx),
	})
	return err
}

func RunMonitorImport(ctx context.Context, importID int64) error {
	imp, err := model.Find[models.MonitorImport](ctx, importID)
	if err != nil {
		return err
	}
	if imp.Status == ImportCompleted {
		return nil
	}
	now := date.Now(ctx)
	staleBefore := now.Add(-importRunLease)
	claimed, err := db.Table("monitor_imports").
		WhereEq("id", imp.ID).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereIn("status", []string{ImportQueued, ImportFailed}).
				OrWhereGroup(func(q *db.Query) *db.Query {
					return q.WhereEq("status", ImportRunning).
						WhereNull("claimed_at").
						OrWhereLt("claimed_at", staleBefore)
				})
		}).
		Update(ctx, db.Values{"status": ImportRunning, "failure": nil, "claimed_at": now, "updated_at": now})
	if err != nil {
		return err
	}
	if claimed == 0 {
		return nil
	}
	imp.Status = ImportRunning
	imp.Failure = nil
	imp.ClaimedAt = &now

	groups, err := importGroups(ctx, imp)
	if err != nil {
		return failMonitorImport(ctx, &imp, err)
	}
	teamGroups, err := model.Query[models.Group]().WhereEq("team_id", imp.TeamID).Get(ctx)
	if err != nil {
		return failMonitorImport(ctx, &imp, err)
	}
	groupsByID := make(map[int64]models.Group, len(teamGroups))
	for _, group := range teamGroups {
		groupsByID[group.ID] = group
	}
	known, err := existingImportTargets(ctx, &imp)
	if err != nil {
		return failMonitorImport(ctx, &imp, err)
	}

	query := model.Query[models.MonitorImportRow]().
		WhereEq("monitor_import_id", imp.ID).
		WhereEq("status", RowReady)
	for rows, err := range query.ChunkByID(ctx, 100) {
		if err != nil {
			return failMonitorImport(ctx, &imp, err)
		}
		for i := range rows {
			rowGroups := groups
			if rows[i].GroupID != nil {
				group, ok := groupsByID[*rows[i].GroupID]
				if !ok {
					return failMonitorImport(ctx, &imp, fmt.Errorf("import %d refers to a group outside the team", imp.ID))
				}
				rowGroups = []models.Group{group}
			}
			if err := importOneRow(ctx, &imp, &rows[i], rowGroups, known); err != nil {
				return failMonitorImport(ctx, &imp, err)
			}
		}
		if err := model.Save(ctx, &imp); err != nil {
			return failMonitorImport(ctx, &imp, err)
		}
	}

	imp.Status = ImportCompleted
	imp.Ready = 0
	if err := model.Save(ctx, &imp); err != nil {
		return err
	}
	return nil
}

func importGroups(ctx context.Context, imp models.MonitorImport) ([]models.Group, error) {
	ids := imp.GroupIDs.V
	if len(ids) == 0 {
		return nil, nil
	}
	groups, err := model.Query[models.Group]().WhereEq("team_id", imp.TeamID).WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(groups) != len(ids) {
		return nil, fmt.Errorf("import %d refers to a group outside the team", imp.ID)
	}
	return groups, nil
}

func importOneRow(ctx context.Context, imp *models.MonitorImport, row *models.MonitorImportRow, groups []models.Group, known map[string]struct{}) error {
	label := row.Label
	if label == "" {
		label = imp.Label
	}
	_, exists := known[row.Canonical]
	imp.Processed++
	if exists {
		category := CategoryAlreadyMonitored
		message := "This value is already monitored."
		row.Status = RowSkipped
		row.ErrorCategory = &category
		row.ErrorMessage = &message
		imp.Skipped++
		return model.Save(ctx, row)
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		count, err := TeamIPCount(ctx, imp.TeamID)
		if imp.Kind == ImportKindDomain {
			count, err = TeamDomainCount(ctx, imp.TeamID)
		}
		if err != nil {
			return err
		}
		if count >= MaxMonitorsPerTeam {
			category := CategoryAlreadyMonitored
			message := "This team already has the maximum number of monitors."
			row.Status = RowSkipped
			row.ErrorCategory = &category
			row.ErrorMessage = &message
			imp.Skipped++
			return model.Save(ctx, row)
		}

		if imp.Kind == ImportKindIP {
			kind, err := ipKind(row.Canonical)
			if err != nil {
				return err
			}
			ip := models.MonitoredIP{TeamID: imp.TeamID, Label: label, Address: row.Canonical, Kind: kind, LastStatus: "unknown"}
			if err := model.Create(ctx, &ip); err != nil {
				return err
			}
			for _, group := range groups {
				if err := model.AttachTo(ctx, &ip, "groups", group.ID); err != nil {
					return err
				}
			}
			return nil
		}
		domain := models.MonitoredDomain{TeamID: imp.TeamID, Label: label, Domain: row.Canonical, LastStatus: "unknown"}
		if err := model.Create(ctx, &domain); err != nil {
			return err
		}
		for _, group := range groups {
			if err := model.AttachTo(ctx, &domain, "groups", group.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if row.Status == RowSkipped {
		return nil
	}

	row.Status = RowImported
	imp.Imported++
	known[row.Canonical] = struct{}{}
	return model.Save(ctx, row)
}

func existingImportTargets(ctx context.Context, imp *models.MonitorImport) (map[string]struct{}, error) {
	known := map[string]struct{}{}
	if imp.Kind == ImportKindIP {
		ips, err := model.Query[models.MonitoredIP]().WhereEq("team_id", imp.TeamID).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			known[canonicalExistingIP(ip.Address)] = struct{}{}
		}
		return known, nil
	}
	domains, err := model.Query[models.MonitoredDomain]().WhereEq("team_id", imp.TeamID).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, domain := range domains {
		known[canonicalExistingDomain(domain.Domain)] = struct{}{}
	}
	return known, nil
}

func ipKind(address string) (string, error) {
	addr, err := netip.ParseAddr(address)
	if err != nil {
		return "", err
	}
	if addr.Unmap().Is4() {
		return "ipv4", nil
	}
	return "ipv6", nil
}

func failMonitorImport(ctx context.Context, imp *models.MonitorImport, cause error) error {
	message := cause.Error()
	imp.Status = ImportFailed
	imp.Failure = &message
	if err := model.Save(ctx, imp); err != nil {
		return err
	}
	return cause
}
