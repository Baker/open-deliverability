package migrations

import (
	"context"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// SQL lower() on SQLite only folds A-Z. strings.ToLower matches the
// lowercase transform on group names and monitor labels.
func lowercaseNames(ctx context.Context) error {
	groups, err := model.Query[models.Group]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range groups {
		next := strings.ToLower(groups[i].Name)
		if next == groups[i].Name {
			continue
		}
		groups[i].Name = next
		if err := model.Save(ctx, &groups[i]); err != nil {
			return err
		}
	}

	ips, err := model.Query[models.MonitoredIP]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range ips {
		next := strings.ToLower(ips[i].Label)
		if next == ips[i].Label {
			continue
		}
		ips[i].Label = next
		if err := model.Save(ctx, &ips[i]); err != nil {
			return err
		}
	}

	domains, err := model.Query[models.MonitoredDomain]().Get(ctx)
	if err != nil {
		return err
	}
	for i := range domains {
		next := strings.ToLower(domains[i].Label)
		if next == domains[i].Label {
			continue
		}
		domains[i].Label = next
		if err := model.Save(ctx, &domains[i]); err != nil {
			return err
		}
	}
	return nil
}
