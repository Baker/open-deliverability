package jobs

var All = []any{
	CheckBlocklists{},
	CheckSeedLinkBlocklists{},
	CheckSeedSendingFCrDNS{},
	ImportMonitors{},
	PollSeedPlacement{},
}
