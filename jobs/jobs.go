package jobs

var All = []any{
	CheckBlocklists{},
	CheckDNSHealth{},
	CheckIPReverseDNS{},
	CheckSeedLinkBlocklists{},
	CheckSeedSendingFCrDNS{},
	ImportMonitors{},
	PollSeedPlacement{},
}
