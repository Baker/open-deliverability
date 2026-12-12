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
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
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
	Name      string  `json:"name"`
	Zone      string  `json:"zone"`
	Kind      string  `json:"kind"`
	QueryZone *string `json:"query_zone"`
	DelistURL *string `json:"delist_url"`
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
		rule.Field(&f.QueryZone, rule.Max(255), dnsZone{}),
		rule.Field(&f.DelistURL, rule.Max(2000), delistURL{}),
	), nil
}

func (f *ListForm) normalize() {
	f.Name = strings.TrimSpace(f.Name)
	f.Zone = strings.Trim(strings.ToLower(strings.TrimSpace(f.Zone)), ".")
	f.Kind = strings.ToLower(strings.TrimSpace(f.Kind))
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
		return field.Fail("The :attribute must be an http or https URL.")
	}
	return nil
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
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
	return link.Scheme == "http" || link.Scheme == "https"
}

type listRow struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Zone      string `json:"zone"`
	Kind      string `json:"kind"`
	Enabled   bool   `json:"enabled"`
	QueryZone string `json:"query_zone"`
	DelistURL string `json:"delist_url"`
	Queries   int    `json:"queries"`
	Errors    int    `json:"errors"`
	AverageMS int    `json:"average_ms"`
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
	summary, err := summarize(r, date.Now(r).Add(-24*time.Hour))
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
			QueryZone: textOf(list.QueryZone), DelistURL: textOf(list.DelistURL),
		}
		if stats, ok := summary[list.ID]; ok {
			row.Queries = stats.queries
			row.Errors = stats.errors
			if stats.queries > 0 {
				row.AverageMS = int(stats.duration / int64(stats.queries))
			}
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
		"ipv4":     ipv4,
		"ipv6":     ipv6,
		"domains":  domains,
		"problems": problems,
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
	inertia.Flash(r, "toast", "Block list updated.")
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
		Name:      form.Name,
		Zone:      form.Zone,
		Kind:      form.Kind,
		Enabled:   true,
		QueryZone: form.QueryZone,
		DelistURL: form.DelistURL,
	}
	if err := model.Create(r, &list); err != nil {
		return web.Fail(err)
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Block list added.")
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
	if err := model.Update(r, &list, db.Values{
		"name":       form.Name,
		"zone":       form.Zone,
		"kind":       form.Kind,
		"query_zone": form.QueryZone,
		"delist_url": form.DelistURL,
	}); err != nil {
		return web.Fail(err)
	}
	if err := actions.RefreshLastStatus(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Block list saved.")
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
	inertia.Flash(r, "toast", "Block list removed.")
	return web.RedirectRoute("blocklists.index")
}

type listStats struct {
	queries  int
	errors   int
	duration int64
}

func summarize(ctx context.Context, since time.Time) (map[int64]listStats, error) {
	checks, err := model.Query[models.BlocklistCheck]().WhereGe("checked_at", since).Get(ctx)
	if err != nil {
		return nil, err
	}
	summary := make(map[int64]listStats, len(checks))
	for _, check := range checks {
		stats := summary[check.BlocklistID]
		stats.queries++
		stats.duration += check.DurationMS
		if check.Status == dnsbl.Error {
			stats.errors++
		}
		summary[check.BlocklistID] = stats
	}
	return summary, nil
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
