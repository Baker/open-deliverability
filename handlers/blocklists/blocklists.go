package blocklists

import (
	"cmp"
	"context"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/catalog"
	"app/dnsbl"
	"app/models"
)

type UpdateList struct {
	Enabled bool `json:"enabled"`
}

func (f *UpdateList) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Enabled))
}

type ListForm struct {
	Name           string  `json:"name"`
	Zone           string  `json:"zone"`
	Kind           string  `json:"kind"`
	TestTarget     string  `json:"test_target"`
	QueryZone      *string `json:"query_zone"`
	ClearQueryZone bool    `json:"clear_query_zone"`
	DelistURL      *string `json:"delist_url"`
}

func (f *ListForm) Rules(r *web.Request) (validation.Rules, error) {
	f.normalize()
	unique := model.Unique[models.Blocklist]("zone").Where("kind", f.Kind)
	if id, err := r.PathInt("blocklist"); err == nil {
		unique = unique.Ignore(id)
	}
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Kind, rule.Required, rule.In("ipv4", "ipv6", "domain")),
		rule.Field(&f.Zone, rule.Required, rule.Max(255), unique),
		rule.Field(&f.TestTarget, rule.Required, rule.Max(255), testTarget{kind: f.Kind}),
		rule.Field(&f.QueryZone, rule.Max(255), dnsZone{}),
		rule.Field(&f.DelistURL, rule.Max(2000), delistURL{}),
	), nil
}

func (f *ListForm) normalize() {
	f.Name = strings.TrimSpace(f.Name)
	f.Zone = strings.Trim(strings.ToLower(strings.TrimSpace(f.Zone)), ".")
	f.Kind = strings.ToLower(strings.TrimSpace(f.Kind))
	f.TestTarget = strings.TrimSpace(f.TestTarget)
	if f.TestTarget == "" && f.Zone != "" && f.Kind != "" {
		f.TestTarget = catalog.DefaultTestTarget(f.Zone, f.Kind)
	}
	f.QueryZone = normalizeZone(f.QueryZone)
	if f.DelistURL != nil {
		link := strings.TrimSpace(*f.DelistURL)
		if link == "" {
			f.DelistURL = nil
		} else {
			f.DelistURL = &link
		}
	}
}

func normalizeZone(value *string) *string {
	if value == nil {
		return nil
	}
	zone := strings.Trim(strings.ToLower(strings.TrimSpace(*value)), ".")
	if zone == "" {
		return nil
	}
	return &zone
}

type testTarget struct {
	kind string
}

func (v testTarget) Validate(_ context.Context, field validation.Field) error {
	target := strings.TrimSpace(fieldText(field))
	if catalog.IsNegativeProbeTarget(target) {
		return field.Fail("The test target must not be a must-not-be-listed probe (for example 127.0.0.1, ::ffff:7f00:1, or INVALID).")
	}
	if err := catalog.ValidateTestTarget(v.kind, target); err != nil {
		return field.Fail(testTargetValidationMessage(v.kind))
	}
	return nil
}

func testTargetValidationMessage(kind string) string {
	switch kind {
	case "ipv4":
		return "The test target must be an IPv4 address for this list."
	case "ipv6":
		return "The test target must be an IPv6 address for this list."
	case "domain":
		return "The test target must be a domain name for this list."
	default:
		return "The test target must match the list kind."
	}
}

type dnsZone struct{}

func (dnsZone) Validate(_ context.Context, field validation.Field) error {
	if hostname(fieldText(field)) {
		return nil
	}
	return field.Fail("The :attribute must be a DNS zone.")
}

type delistURL struct{}

func (delistURL) Validate(_ context.Context, field validation.Field) error {
	text := fieldText(field)
	substituted := strings.ReplaceAll(text, "{target}", "example.com")
	if strings.ContainsAny(substituted, "{} \t") || !httpLink(substituted) {
		return field.Fail("The :attribute must be an https URL.")
	}
	return nil
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func hasQueryZone(zone *crypt.Encrypted[string]) bool {
	return zone != nil && zone.Value != ""
}

// queryLabel is the lookup name with the private label replaced. A query
// zone that is not the public zone plus a key stays off the page.
func queryLabel(public string, zone *crypt.Encrypted[string]) string {
	if !hasQueryZone(zone) {
		return ""
	}
	secret := zone.Value
	suffix := "." + public
	if !strings.HasSuffix(secret, suffix) {
		return ""
	}
	head := strings.TrimSuffix(secret, suffix)
	if head == "" {
		return ""
	}
	labels := strings.Split(head, ".")
	for i, label := range labels {
		if label == "" {
			return ""
		}
		labels[i] = "●●●●"
	}
	return strings.Join(labels, ".") + suffix
}

func encryptedZone(zone *string) *crypt.Encrypted[string] {
	if zone == nil {
		return nil
	}
	sealed := crypt.NewEncrypted(*zone)
	return &sealed
}

func fieldText(field validation.Field) string {
	switch value := field.Value.(type) {
	case string:
		return value
	case *string:
		if value == nil {
			return ""
		}
		return *value
	default:
		return ""
	}
}

func hostname(value string) bool {
	if value == "" || len(value) > 253 || !strings.Contains(value, ".") || strings.Contains(value, "..") {
		return false
	}
	for label := range strings.SplitSeq(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

func httpLink(text string) bool {
	link, err := url.Parse(text)
	if err != nil || link.Host == "" || link.Hostname() == "" {
		return false
	}
	return link.Scheme == "https"
}

type listRow struct {
	ID                    int64      `json:"id"`
	Name                  string     `json:"name"`
	Zone                  string     `json:"zone"`
	Kind                  string     `json:"kind"`
	Enabled               bool       `json:"enabled"`
	TestTarget            string     `json:"test_target"`
	ZoneHealthStatus      string     `json:"zone_health_status"`
	ZoneHealthReason      string     `json:"zone_health_reason"`
	ZoneHealthTestedAt    *time.Time `json:"zone_health_tested_at"`
	ZoneHealthSkipped     bool       `json:"zone_health_skipped"`
	ZoneHealthKeyRequired bool       `json:"zone_health_key_required"`
	HasQueryZone          bool       `json:"has_query_zone"`
	QueryLabel            string     `json:"query_label"`
	DelistURL             string     `json:"delist_url"`
	Queries               int        `json:"queries"`
	Errors                int        `json:"errors"`
	AverageMS             int        `json:"average_ms"`
}

type problemRow struct {
	CheckedAt  time.Time `json:"checked_at"`
	Name       string    `json:"name"`
	Zone       string    `json:"zone"`
	Target     string    `json:"target"`
	DurationMS int64     `json:"duration_ms"`
	Status     string    `json:"status"`
	Error      string    `json:"error"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageBlocklists()); err != nil {
		return web.Fail(err)
	}
	lists, err := model.Query[models.Blocklist]().OrderBy("kind").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	labels := make(map[int64]listLabel, len(lists))
	for _, list := range lists {
		labels[list.ID] = listLabel{Name: list.Name, Enabled: list.Enabled}
	}
	trends, activity, standouts, series, err := lookupTrends(r, date.Now(r), labels)
	if err != nil {
		return web.Fail(err)
	}
	problems, err := problems(r)
	if err != nil {
		return web.Fail(err)
	}

	ipv4 := make([]listRow, 0)
	ipv6 := make([]listRow, 0)
	domains := make([]listRow, 0)
	for _, list := range lists {
		row := listRow{
			ID: list.ID, Name: list.Name, Zone: list.Zone, Kind: list.Kind, Enabled: list.Enabled,
			TestTarget: list.TestTarget, ZoneHealthStatus: list.ZoneHealthStatus, ZoneHealthTestedAt: list.ZoneHealthTestedAt,
			HasQueryZone: hasQueryZone(list.QueryZone), QueryLabel: queryLabel(list.Zone, list.QueryZone), DelistURL: textOf(list.DelistURL),
			ZoneHealthSkipped:     actions.SkipsZoneHealth(list),
			ZoneHealthKeyRequired: catalog.KeyRequired(list.Zone),
		}
		if list.ZoneHealthReason != nil {
			row.ZoneHealthReason = *list.ZoneHealthReason
		}
		if stats, ok := activity["day"][list.ID]; ok {
			row.Queries = stats.Queries
			row.Errors = stats.Errors
			row.AverageMS = stats.AverageMS
		}
		switch list.Kind {
		case "ipv6":
			ipv6 = append(ipv6, row)
		case "domain":
			domains = append(domains, row)
		default:
			ipv4 = append(ipv4, row)
		}
	}
	return inertia.Render("Admin/Blocklists", inertia.Props{
		"ipv4":      ipv4,
		"ipv6":      ipv6,
		"domains":   domains,
		"problems":  problems,
		"trends":    trends,
		"activity":  activity,
		"standouts": standouts,
		"series":    series,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageBlocklists()); err != nil {
		return web.Fail(err)
	}
	list, err := model.FromRoute[models.Blocklist](r, "blocklist")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateList]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &list, db.Values{"enabled": form.Enabled}); err != nil {
		return web.Fail(err)
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist updated.")
	return web.RedirectRoute("blocklists.index")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageBlocklists()); err != nil {
		return web.Fail(err)
	}
	form, err := r.ValidateIn[ListForm]("create")
	if err != nil {
		return web.Fail(err)
	}
	list := models.Blocklist{
		Name:             form.Name,
		Zone:             form.Zone,
		Kind:             form.Kind,
		Enabled:          true,
		TestTarget:       form.TestTarget,
		ZoneHealthStatus: models.ZoneHealthUnknown,
		QueryZone:        encryptedZone(form.QueryZone),
		DelistURL:        form.DelistURL,
	}
	if list.TestTarget == "" {
		list.TestTarget = catalog.DefaultTestTarget(form.Zone, form.Kind)
	}
	if err := model.Create(r, &list); err != nil {
		return web.Fail(err)
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist added.")
	return web.RedirectRoute("blocklists.index")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageBlocklists()); err != nil {
		return web.Fail(err)
	}
	list, err := model.FromRoute[models.Blocklist](r, "blocklist")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.ValidateIn[ListForm]("edit-" + strconv.FormatInt(list.ID, 10))
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{
		"name":        form.Name,
		"zone":        form.Zone,
		"kind":        form.Kind,
		"test_target": form.TestTarget,
		"delist_url":  form.DelistURL,
	}
	if form.QueryZone != nil {
		values["query_zone"] = *form.QueryZone
	} else if form.ClearQueryZone {
		values["query_zone"] = nil
	}
	shouldReprobe := form.TestTarget != list.TestTarget || form.Zone != list.Zone || form.Kind != list.Kind
	if err := model.Update(r, &list, values); err != nil {
		return web.Fail(err)
	}
	if shouldReprobe {
		stored, err := model.Find[models.Blocklist](r, list.ID)
		if err != nil {
			return web.Fail(err)
		}
		if err := actions.ProbeZoneHealth(r, &stored); err != nil {
			return web.Fail(err)
		}
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist saved.")
	return web.RedirectRoute("blocklists.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageBlocklists()); err != nil {
		return web.Fail(err)
	}
	list, err := model.FromRoute[models.Blocklist](r, "blocklist")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &list); err != nil {
		return web.Fail(err)
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Blocklist removed.")
	return web.RedirectRoute("blocklists.index")
}

type trendPoint struct {
	At         time.Time `json:"at"`
	Queries    int       `json:"queries"`
	Errors     int       `json:"errors"`
	AverageMS  int       `json:"average_ms"`
	DurationMS int64     `json:"duration_ms"`
}

type listActivity struct {
	Queries   int `json:"queries"`
	Errors    int `json:"errors"`
	AverageMS int `json:"average_ms"`
	duration  int64
}

type lookupSample struct {
	BlocklistID int64
	CheckedAt   time.Time
	DurationMS  int64
	Status      string
}

type bucketStats struct {
	queries  int
	errors   int
	duration int64
}

type listLabel struct {
	Name    string
	Enabled bool
}

type standout struct {
	ID      int64        `json:"id"`
	Name    string       `json:"name"`
	Enabled bool         `json:"enabled"`
	Points  []trendPoint `json:"points"`
}

type trendWindow struct {
	name    string
	start   time.Time
	step    time.Duration
	buckets int
	points  []trendPoint
	lists   map[int64]*listActivity
	rows    map[int64][]bucketStats
}

func lookupTrends(ctx context.Context, now time.Time, labels map[int64]listLabel) (map[string][]trendPoint, map[string]map[int64]listActivity, map[string][]standout, map[string]map[int64]standout, error) {
	windows := openWindows(now)
	earliest := windows[0].start
	for _, window := range windows[1:] {
		if window.start.Before(earliest) {
			earliest = window.start
		}
	}
	var samples []lookupSample
	err := db.Table("blocklist_checks").
		Select("blocklist_id", "checked_at", "duration_ms", "status").
		WhereGe("checked_at", earliest).
		GetInto(ctx, &samples)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	for _, sample := range samples {
		enabled := labels[sample.BlocklistID].Enabled
		for _, window := range windows {
			window.add(sample, enabled)
		}
	}
	trends := make(map[string][]trendPoint, len(windows))
	activity := make(map[string]map[int64]listActivity, len(windows))
	standouts := make(map[string][]standout, len(windows))
	series := make(map[string]map[int64]standout, len(windows))
	for _, window := range windows {
		trends[window.name] = window.points
		activity[window.name] = window.finish()
		standouts[window.name] = window.standouts(labels)
		series[window.name] = window.series(labels)
	}
	return trends, activity, standouts, series, nil
}

func openWindows(now time.Time) []*trendWindow {
	specs := []struct {
		name    string
		buckets int
		step    time.Duration
	}{
		{name: "day", buckets: 24, step: time.Hour},
		{name: "week", buckets: 28, step: 6 * time.Hour},
		{name: "month", buckets: 30, step: 24 * time.Hour},
	}
	windows := make([]*trendWindow, len(specs))
	for i, spec := range specs {
		end := now.Truncate(spec.step).Add(spec.step)
		start := end.Add(-spec.step * time.Duration(spec.buckets))
		points := make([]trendPoint, spec.buckets)
		for n := range points {
			points[n].At = start.Add(spec.step * time.Duration(n))
		}
		windows[i] = &trendWindow{
			name: spec.name, start: start, step: spec.step, buckets: spec.buckets,
			points: points, lists: map[int64]*listActivity{}, rows: map[int64][]bucketStats{},
		}
	}
	return windows
}

func (w *trendWindow) add(sample lookupSample, enabled bool) {
	index := int(sample.CheckedAt.Sub(w.start) / w.step)
	if index < 0 || index >= w.buckets {
		return
	}
	if enabled {
		point := &w.points[index]
		point.Queries++
		point.DurationMS += sample.DurationMS
		if sample.Status == dnsbl.Error {
			point.Errors++
		}
	}
	stats := w.lists[sample.BlocklistID]
	if stats == nil {
		stats = &listActivity{}
		w.lists[sample.BlocklistID] = stats
	}
	stats.Queries++
	stats.duration += sample.DurationMS
	rows := w.rows[sample.BlocklistID]
	if rows == nil {
		rows = make([]bucketStats, w.buckets)
		w.rows[sample.BlocklistID] = rows
	}
	rows[index].queries++
	rows[index].duration += sample.DurationMS
	if sample.Status == dnsbl.Error {
		stats.Errors++
		rows[index].errors++
	}
}

// A list is drawn on its own when it is on, enough lookups failed, or it is
// at least twice as slow as the lists that are still on. A disabled list
// stays out of that line.
func (w *trendWindow) standouts(labels map[int64]listLabel) []standout {
	var fleetQueries int
	var fleetDuration int64
	for _, point := range w.points {
		fleetQueries += point.Queries
		fleetDuration += point.DurationMS
	}
	fleetAvg := 0
	if fleetQueries > 0 {
		fleetAvg = int(fleetDuration / int64(fleetQueries))
	}
	type candidate struct {
		id      int64
		rate    int
		latency int
	}
	picked := make([]candidate, 0)
	for id, stats := range w.lists {
		if !labels[id].Enabled || stats.Queries < 4 {
			continue
		}
		rate := (stats.Errors*100 + stats.Queries/2) / stats.Queries
		slow := fleetAvg > 0 && stats.AverageMS >= fleetAvg*2
		if rate < 30 && !slow {
			continue
		}
		picked = append(picked, candidate{id: id, rate: rate, latency: stats.AverageMS})
	}
	slices.SortFunc(picked, func(a, b candidate) int {
		if (a.rate >= 30) != (b.rate >= 30) {
			if a.rate >= 30 {
				return -1
			}
			return 1
		}
		if a.rate >= 30 {
			if c := cmp.Compare(b.rate, a.rate); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(b.latency, a.latency); c != 0 {
			return c
		}
		return cmp.Compare(a.id, b.id)
	})
	if len(picked) > 8 {
		picked = picked[:8]
	}
	out := make([]standout, 0, len(picked))
	for _, item := range picked {
		label := labels[item.id]
		out = append(out, standout{ID: item.id, Name: label.Name, Enabled: label.Enabled, Points: w.pointsFor(item.id)})
	}
	return out
}

func (w *trendWindow) series(labels map[int64]listLabel) map[int64]standout {
	out := make(map[int64]standout, len(w.rows))
	for id := range w.rows {
		label := labels[id]
		out[id] = standout{ID: id, Name: label.Name, Enabled: label.Enabled, Points: w.pointsFor(id)}
	}
	return out
}

func (w *trendWindow) pointsFor(id int64) []trendPoint {
	points := make([]trendPoint, w.buckets)
	rows := w.rows[id]
	for i := range points {
		points[i].At = w.points[i].At
		points[i].Queries = rows[i].queries
		points[i].Errors = rows[i].errors
		points[i].DurationMS = rows[i].duration
		if rows[i].queries > 0 {
			points[i].AverageMS = int(rows[i].duration / int64(rows[i].queries))
		}
	}
	return points
}

func (w *trendWindow) finish() map[int64]listActivity {
	for i := range w.points {
		if w.points[i].Queries > 0 {
			w.points[i].AverageMS = int(w.points[i].DurationMS / int64(w.points[i].Queries))
		}
	}
	out := make(map[int64]listActivity, len(w.lists))
	for id, stats := range w.lists {
		if stats.Queries > 0 {
			stats.AverageMS = int(stats.duration / int64(stats.Queries))
		}
		out[id] = *stats
	}
	return out
}

func problems(ctx context.Context) ([]problemRow, error) {
	failed, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereEq("status", dnsbl.Error).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(40).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	slow, err := model.Query[models.BlocklistCheck]().
		With("blocklist").
		WhereGe("duration_ms", 1000).
		Latest("checked_at").
		OrderByDesc("id").
		Limit(40).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(failed)+len(slow))
	merged := make([]models.BlocklistCheck, 0, len(failed)+len(slow))
	for _, check := range append(failed, slow...) {
		if _, ok := seen[check.ID]; ok {
			continue
		}
		seen[check.ID] = struct{}{}
		merged = append(merged, check)
	}
	slices.SortFunc(merged, func(a, b models.BlocklistCheck) int {
		if c := b.CheckedAt.Compare(a.CheckedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	if len(merged) > 40 {
		merged = merged[:40]
	}
	names, err := targetNames(ctx, merged)
	if err != nil {
		return nil, err
	}
	rows := make([]problemRow, 0, len(merged))
	for _, check := range merged {
		row := problemRow{
			CheckedAt:  check.CheckedAt,
			Target:     names[check.TargetType+":"+strconv.FormatInt(check.TargetID, 10)],
			DurationMS: check.DurationMS,
			Status:     check.Status,
		}
		if check.Error != nil {
			row.Error = *check.Error
		}
		if check.Blocklist != nil {
			row.Name = check.Blocklist.Name
			row.Zone = check.Blocklist.Zone
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func targetNames(ctx context.Context, checks []models.BlocklistCheck) (map[string]string, error) {
	var ipIDs, domainIDs []int64
	for _, check := range checks {
		switch check.TargetType {
		case "monitored_ip":
			ipIDs = append(ipIDs, check.TargetID)
		case "monitored_domain":
			domainIDs = append(domainIDs, check.TargetID)
		}
	}
	names := map[string]string{}
	if len(ipIDs) > 0 {
		ips, err := model.Query[models.MonitoredIP]().WhereIn("id", ipIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			names["monitored_ip:"+strconv.FormatInt(ip.ID, 10)] = ip.Address
		}
	}
	if len(domainIDs) > 0 {
		domains, err := model.Query[models.MonitoredDomain]().WhereIn("id", domainIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, domain := range domains {
			names["monitored_domain:"+strconv.FormatInt(domain.ID, 10)] = domain.Domain
		}
	}
	return names, nil
}
