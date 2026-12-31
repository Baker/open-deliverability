package jobs

var All = []any{
	CheckBlocklists{},
	CheckDNSHealth{},
	CheckIPReverseDNS{},
	ImportMonitors{},
	PollSeedPlacement{},
}
