package actions

import (
	"context"
	"errors"
	"sort"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
)

type ImportChoice struct {
	SourceLine int    `json:"source_line"`
	RawValue   string `json:"raw_value"`
	Value      string `json:"value"`
	Label      string `json:"label"`
	GroupID    *int64 `json:"group_id,omitzero"`
	GroupName  string `json:"group_name,omitzero"`
	Count      int    `json:"count"`
}

type ImportProblem struct {
	SourceLine int    `json:"source_line"`
	RawValue   string `json:"raw_value"`
	Value      string `json:"value"`
	Category   string `json:"category"`
	Message    string `json:"message"`
	Count      int    `json:"count"`
}

type ImportProblemGroup struct {
	Category string          `json:"category"`
	Label    string          `json:"label"`
	Count    int             `json:"count"`
	Rows     []ImportProblem `json:"rows"`
}

func ReviewMonitorImport(ctx context.Context, imp models.MonitorImport, page pagination.Page) (*pagination.Paginator[ImportChoice], []ImportProblemGroup, error) {
	rows, err := model.Query[models.MonitorImportRow]().
		WhereEq("monitor_import_id", imp.ID).
		OrderBy("source_line").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	teamGroups, err := model.Query[models.Group]().WhereEq("team_id", imp.TeamID).Get(ctx)
	if err != nil {
		return nil, nil, err
	}
	groupNames := make(map[int64]string, len(teamGroups))
	for _, group := range teamGroups {
		groupNames[group.ID] = group.Name
	}

	choices := map[int]*ImportChoice{}
	var choiceOrder []int
	problems := map[string]map[int]*ImportProblem{}
	for _, row := range rows {
		if row.Status == RowReady || row.Status == RowImported {
			choice, ok := choices[row.SourceLine]
			if !ok {
				choice = &ImportChoice{
					SourceLine: row.SourceLine,
					RawValue:   row.RawValue,
					Value:      DisplayImportValue(imp.Kind, row.RawValue, row.Canonical),
					Label:      row.Label,
					GroupID:    row.GroupID,
				}
				if row.GroupID != nil {
					choice.GroupName = groupNames[*row.GroupID]
				}
				choices[row.SourceLine] = choice
				choiceOrder = append(choiceOrder, row.SourceLine)
			}
			choice.Count++
			continue
		}
		if row.ErrorCategory == nil {
			continue
		}
		category := *row.ErrorCategory
		if problems[category] == nil {
			problems[category] = map[int]*ImportProblem{}
		}
		problem, ok := problems[category][row.SourceLine]
		if !ok {
			message := ""
			if row.ErrorMessage != nil {
				message = *row.ErrorMessage
			}
			problem = &ImportProblem{
				SourceLine: row.SourceLine,
				RawValue:   row.RawValue,
				Value:      DisplayImportValue(imp.Kind, row.RawValue, row.Canonical),
				Category:   category,
				Message:    message,
			}
			problems[category][row.SourceLine] = problem
		}
		problem.Count++
	}

	all := make([]ImportChoice, 0, len(choiceOrder))
	for _, line := range choiceOrder {
		all = append(all, *choices[line])
	}
	if page.Number < 1 {
		page.Number = 1
	}
	if page.Size < 1 {
		page.Size = 25
	}
	start := page.Offset()
	if start > len(all) {
		start = len(all)
	}
	end := start + page.Size
	if end > len(all) {
		end = len(all)
	}
	paginator := pagination.New(all[start:end], len(all), page)

	order := []string{
		CategoryInvalidAddress,
		CategoryInvalidRange,
		CategoryRangeTooLarge,
		CategoryInvalidDomain,
		CategoryDuplicateInFile,
		CategoryAlreadyMonitored,
		CategoryUnreadableRow,
	}
	groups := make([]ImportProblemGroup, 0, len(problems))
	seen := map[string]bool{}
	for _, category := range order {
		group, ok := problemGroup(category, problems[category])
		if !ok {
			continue
		}
		groups = append(groups, group)
		seen[category] = true
	}
	for category, rows := range problems {
		if seen[category] {
			continue
		}
		group, ok := problemGroup(category, rows)
		if ok {
			groups = append(groups, group)
		}
	}
	return paginator, groups, nil
}

func problemGroup(category string, rows map[int]*ImportProblem) (ImportProblemGroup, bool) {
	if len(rows) == 0 {
		return ImportProblemGroup{}, false
	}
	group := ImportProblemGroup{Category: category, Label: ImportCategoryLabel(category)}
	lines := make([]int, 0, len(rows))
	for line := range rows {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	for _, line := range lines {
		group.Rows = append(group.Rows, *rows[line])
		group.Count += rows[line].Count
	}
	return group, true
}

func ImportCategoryLabel(category string) string {
	switch category {
	case CategoryInvalidAddress:
		return "Invalid address"
	case CategoryInvalidRange:
		return "Invalid range"
	case CategoryRangeTooLarge:
		return "Range too large"
	case CategoryInvalidDomain:
		return "Invalid domain"
	case CategoryDuplicateInFile:
		return "Duplicate in file"
	case CategoryAlreadyMonitored:
		return "Already monitored"
	case CategoryUnreadableRow:
		return "Unreadable row"
	default:
		return category
	}
}

var ErrImportLineMissing = errors.New("import line is missing")

func UpdateMonitorImportLine(ctx context.Context, imp *models.MonitorImport, line int, label string, groupID *int64) error {
	draft := db.Table("monitor_imports").Select("id").WhereEq("id", imp.ID).WhereEq("status", ImportDraft)
	n, err := db.Table("monitor_import_rows").
		WhereEq("monitor_import_id", imp.ID).
		WhereIn("monitor_import_id", draft).
		WhereEq("source_line", line).
		WhereEq("status", RowReady).
		Update(ctx, db.Values{
			"label":      label,
			"group_id":   groupID,
			"updated_at": date.Now(ctx),
		})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrImportLineMissing
	}
	return nil
}

func FindOrCreateImportGroup(ctx context.Context, teamID int64, name string) (models.Group, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	group, err := model.Query[models.Group]().WhereEq("team_id", teamID).WhereEq("name", name).First(ctx)
	if err == nil {
		return group, nil
	}
	if !db.IsNotFound(err) {
		return models.Group{}, err
	}
	group = models.Group{TeamID: teamID, Name: name}
	if err := model.Create(ctx, &group); err != nil {
		return models.Group{}, err
	}
	return group, nil
}

func RemoveMonitorImportLine(ctx context.Context, imp *models.MonitorImport, line int) error {
	draft := db.Table("monitor_imports").Select("id").WhereEq("id", imp.ID).WhereEq("status", ImportDraft)
	_, err := model.Query[models.MonitorImportRow]().
		WhereEq("monitor_import_id", imp.ID).
		WhereIn("monitor_import_id", draft).
		WhereEq("source_line", line).
		WhereEq("status", RowReady).
		Delete(ctx)
	if err != nil {
		return err
	}
	return RecountMonitorImport(ctx, imp)
}

func LatestMonitorImport(ctx context.Context, teamID int64, kind string) (*models.MonitorImport, error) {
	imp, err := model.Query[models.MonitorImport]().
		WhereEq("team_id", teamID).
		WhereEq("kind", kind).
		Latest("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &imp, nil
}

func MonitorImportBanner(ctx context.Context, user *models.User, kind string) (*models.MonitorImport, error) {
	teamID, ok := user.ActiveTeamID(ctx)
	if !ok {
		return nil, nil
	}
	latest, err := LatestMonitorImport(ctx, teamID, kind)
	if err != nil || latest == nil {
		return latest, err
	}
	if dismissed := dismissedImportID(user, kind); dismissed != nil && *dismissed == latest.ID {
		return nil, nil
	}
	return latest, nil
}

func DismissMonitorImportBanner(ctx context.Context, user *models.User, imp models.MonitorImport) error {
	if imp.Kind == ImportKindIP {
		user.DismissedIPImportID = &imp.ID
	} else {
		user.DismissedDomainImportID = &imp.ID
	}
	return model.Save(ctx, user)
}

func dismissedImportID(user *models.User, kind string) *int64 {
	if kind == ImportKindIP {
		return user.DismissedIPImportID
	}
	return user.DismissedDomainImportID
}
