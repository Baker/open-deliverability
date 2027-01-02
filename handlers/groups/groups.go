package groups

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type GroupForm struct {
	Name        string  `json:"name" transform:"lowercase"`
	Description *string `json:"description"`
}

func (f *GroupForm) Rules(r *web.Request) (validation.Rules, error) {
	f.Name = strings.TrimSpace(f.Name)
	if f.Description != nil {
		trimmed := strings.TrimSpace(*f.Description)
		if trimmed == "" {
			f.Description = nil
		} else {
			f.Description = &trimmed
		}
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	unique := model.Unique[models.Group]("name").Where("team_id", teamID).IgnoreCase()
	if id, err := r.PathInt("group"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)

	rows, err := model.Query[models.Group]().
		WhereEq("team_id", teamID).
		WithCount("ips", "domains").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Index", inertia.Props{"groups": rows})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}

	group := models.Group{TeamID: teamID, Name: form.Name, Description: form.Description}
	if err := model.Create(r, &group); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Group created.")
	return web.RedirectRoute("groups.show", "group", group.ID)
}

func Show(r *web.Request) *web.Response {
	group, failed := Find(r)
	if failed != nil {
		return failed
	}
	if err := model.LoadWhere(r, &group, "ips", func(q *model.Builder[models.MonitoredIP]) *model.Builder[models.MonitoredIP] {
		return q.OrderBy("address").OrderBy("id")
	}); err != nil {
		return web.Fail(err)
	}
	if err := model.LoadWhere(r, &group, "domains", func(q *model.Builder[models.MonitoredDomain]) *model.Builder[models.MonitoredDomain] {
		return q.OrderBy("domain").OrderBy("id")
	}); err != nil {
		return web.Fail(err)
	}

	ips, err := model.Query[models.MonitoredIP]().
		WhereEq("team_id", group.TeamID).
		WhereDoesntHaveRelationEq("groups", "id", group.ID).
		OrderBy("address").
		OrderBy("id").
		Limit(actions.MaxAvailableGroupMonitors).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	domains, err := model.Query[models.MonitoredDomain]().
		WhereEq("team_id", group.TeamID).
		WhereDoesntHaveRelationEq("groups", "id", group.ID).
		OrderBy("domain").
		OrderBy("id").
		Limit(actions.MaxAvailableGroupMonitors).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Show", inertia.Props{
		"group":             group,
		"available_ips":     ips,
		"available_domains": domains,
	})
}

func Update(r *web.Request) *web.Response {
	group, failed := Find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.UpdateGroup(&group)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}

	group.Name = form.Name
	group.Description = form.Description
	if err := model.Save(r, &group); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Group updated.")
	return web.RedirectRoute("groups.show", "group", group.ID)
}

func Destroy(r *web.Request) *web.Response {
	group, failed := Find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.DeleteGroup(&group)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Group deleted.")
	return web.RedirectRoute("groups.index")
}

func Find(r *web.Request) (models.Group, *web.Response) {
	if err := auth.Authorize(r, models.UseTeam()); err != nil {
		return models.Group{}, web.Fail(err)
	}
	teamID, _ := models.CurrentUser(r).ActiveTeamID(r)
	group, err := model.Query[models.Group]().WhereEq("team_id", teamID).FromRoute(r, "group")
	if err != nil {
		return models.Group{}, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewGroup(&group)); err != nil {
		return models.Group{}, web.Fail(err)
	}
	return group, nil
}
