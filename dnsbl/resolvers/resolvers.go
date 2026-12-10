package resolvers

import "strings"

// A list reads one DNSBL answer. Status comes back unchanged when the list
// has nothing to add. Note is the short label shown beside the return code.
type List func(status, code string) (string, string)

var lists = map[string]List{}

func Register(list List, zones ...string) {
	for _, zone := range zones {
		lists[zoneKey(zone)] = list
	}
}

func Apply(zone, status, code string) (string, string) {
	list, ok := lists[zoneKey(zone)]
	if !ok {
		return status, ""
	}
	return list(status, code)
}

func zoneKey(zone string) string {
	return strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
}

func Note(zone, code string) string {
	_, note := Apply(zone, "", code)
	return note
}
