package jobs

var All = []any{
	CheckBlocklists{},
	CheckZoneHealth{},
	ImportMonitors{},
	PollSeedPlacement{},
}
