//go:build ignore

// Emit JSON result blobs for M4 PR screenshots (via models.IPReverseDNSResultFrom).
package main

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"os"

	"app/dnsbl"
	"app/models"
)

type ipSpec struct {
	Kind    string `json:"kind"`
	Address string `json:"address"`
	Label   string `json:"label"`
}

type scene struct {
	File string          `json:"file"`
	IP   ipSpec          `json:"ip"`
	Row  json.RawMessage `json:"row"`
}

func mustAddr(s string) netip.Addr { return netip.MustParseAddr(s) }

func partialNames() []string {
	names := make([]string, 12)
	for i := range names {
		names[i] = fmt.Sprintf("ptr%d.example.com", i)
	}
	return names
}

func partialForwards(monitor, wrong string, match bool, n int) []dnsbl.FCrDNSForwardLookup {
	addr := mustAddr(monitor)
	wrongAddr := mustAddr(wrong)
	out := make([]dnsbl.FCrDNSForwardLookup, n)
	for i := range out {
		name := fmt.Sprintf("ptr%d.example.com", i)
		if match {
			out[i] = dnsbl.FCrDNSForwardLookup{Name: name, Addrs: []netip.Addr{addr}}
		} else {
			out[i] = dnsbl.FCrDNSForwardLookup{Name: name, Addrs: []netip.Addr{wrongAddr}}
		}
	}
	return out
}

func row(addr netip.Addr, got dnsbl.FCrDNSResult) json.RawMessage {
	stored := models.IPReverseDNSResultFrom(addr, got)
	b, err := json.Marshal(stored)
	if err != nil {
		panic(err)
	}
	return b
}

func sceneRow(file, kind, address, label string, addr netip.Addr, got dnsbl.FCrDNSResult) scene {
	r := row(addr, got)
	return scene{File: file, IP: ipSpec{Kind: kind, Address: address, Label: label}, Row: r}
}

func main() {
	scenes := []scene{
		{File: "never-checked", IP: ipSpec{Kind: "ipv4", Address: "198.18.0.10", Label: "M4 never checked"}, Row: nil},
		sceneRow("forward-confirmed", "ipv4", "198.18.0.11", "M4 confirmed", mustAddr("198.18.0.11"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSForwardConfirmed,
			Names:  []string{"mail.example.com"},
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "mail.example.com", Addrs: []netip.Addr{mustAddr("198.18.0.11")},
			}},
			Confirmed: "mail.example.com",
		}),
		sceneRow("missing", "ipv4", "198.18.0.12", "M4 missing", mustAddr("198.18.0.12"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMissing,
		}),
		sceneRow("mismatch", "ipv4", "198.18.0.13", "M4 mismatch", mustAddr("198.18.0.13"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Names:  []string{"mail.example.com"},
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "mail.example.com", Addrs: []netip.Addr{mustAddr("198.18.0.99")},
			}},
		}),
		sceneRow("error", "ipv4", "198.18.0.14", "M4 error", mustAddr("198.18.0.14"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSError, ErrReason: "DNS lookup timed out",
		}),
		sceneRow("partial-truncated-error", "ipv4", "198.18.0.15", "M4 partial error", mustAddr("198.18.0.15"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSError, Truncated: true, ErrReason: dnsbl.FCrDNSTruncatedReason(),
			Names: partialNames(), Forwards: partialForwards("198.18.0.15", "198.18.0.99", false, 10),
		}),
		sceneRow("partial-truncated-confirmed", "ipv4", "198.18.0.16", "M4 partial confirmed", mustAddr("198.18.0.16"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSForwardConfirmed, Truncated: true, Confirmed: "ptr0.example.com",
			Names: partialNames(), Forwards: partialForwards("198.18.0.16", "198.18.0.99", true, 10),
		}),
		sceneRow("skipped-private", "ipv4", "10.0.0.5", "M4 private", mustAddr("10.0.0.5"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSSkipped, SkipKind: "private",
		}),
		sceneRow("skipped-broadcast", "ipv4", "255.255.255.255", "M4 broadcast", mustAddr("255.255.255.255"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSSkipped, SkipKind: "broadcast",
		}),
		sceneRow("skipped-ula-ipv6", "ipv6", "fd12::1", "M4 ULA", mustAddr("fd12::1"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSSkipped, SkipKind: "private",
		}),
		sceneRow("root-ptr-mismatch", "ipv4", "198.18.0.17", "M4 root PTR", mustAddr("198.18.0.17"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch, Names: []string{"."}, ErrReason: "root_ptr",
			Forwards: []dnsbl.FCrDNSForwardLookup{{Name: "."}},
		}),
		sceneRow("ipv4-mapped", "ipv6", "::ffff:198.18.0.20", "M4 mapped", mustAddr("::ffff:198.18.0.20"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSForwardConfirmed,
			Names:  []string{"mail.example.com"},
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "mail.example.com", Addrs: []netip.Addr{mustAddr("198.18.0.20")},
			}},
			Confirmed: "mail.example.com",
		}),
		sceneRow("forward-confirmed-ipv6", "ipv6", "2606:4700::11", "M4 v6 confirmed", mustAddr("2606:4700::11"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSForwardConfirmed,
			Names:  []string{"v6.example.com"},
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "v6.example.com", Addrs: []netip.Addr{mustAddr("2606:4700::11")},
			}},
			Confirmed: "v6.example.com",
		}),
		sceneRow("missing-ipv6", "ipv6", "2606:4700::12", "M4 v6 missing", mustAddr("2606:4700::12"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMissing,
		}),
		sceneRow("mismatch-ipv6", "ipv6", "2606:4700::13", "M4 v6 mismatch", mustAddr("2606:4700::13"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSMismatch,
			Names:  []string{"v6.example.com"},
			Forwards: []dnsbl.FCrDNSForwardLookup{{
				Name: "v6.example.com", Addrs: []netip.Addr{mustAddr("2606:4700::99")},
			}},
		}),
		sceneRow("partial-truncated-confirmed-ipv6", "ipv6", "2606:4700::15", "M4 v6 partial ok", mustAddr("2606:4700::15"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSForwardConfirmed, Truncated: true, Confirmed: "ptr0.example.com",
			Names: partialNames(), Forwards: partialForwards("2606:4700::15", "2606:4700::99", true, 10),
		}),
		sceneRow("partial-truncated-error-ipv6", "ipv6", "2606:4700::16", "M4 v6 partial err", mustAddr("2606:4700::16"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSError, Truncated: true, ErrReason: dnsbl.FCrDNSTruncatedReason(),
			Names: partialNames(), Forwards: partialForwards("2606:4700::16", "2606:4700::99", false, 10),
		}),
		sceneRow("error-ipv6", "ipv6", "2606:4700::14", "M4 v6 error", mustAddr("2606:4700::14"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSError, ErrReason: "DNS lookup failed.",
		}),
		sceneRow("skipped-loopback-ipv6", "ipv6", "::1", "M4 loopback", mustAddr("::1"), dnsbl.FCrDNSResult{
			Status: dnsbl.FCrDNSSkipped, SkipKind: "loopback",
		}),
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(scenes); err != nil {
		panic(err)
	}
}
