package jobs

var All = []any{
	CheckBlocklists{},
	CheckSeedLinkBlocklists{},
	ImportMonitors{},
	PollSeedPlacement{},
}
