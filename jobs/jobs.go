package jobs

var All = []any{
	CheckBlocklists{},
	CheckDNSHealth{},
	ImportMonitors{},
	PollSeedPlacement{},
}
