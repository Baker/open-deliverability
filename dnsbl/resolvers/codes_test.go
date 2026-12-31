package resolvers

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestReputationListsPublishTheirCodes(t *testing.T) {
	cases := []struct {
		zone   string
		code   string
		status string
		note   string
	}{
		{"hostkarma.junkemailfilter.com", "127.0.0.1", "clean", "whitelist"},
		{"hostkarma.junkemailfilter.com", "127.0.0.2", "listed", "blacklist"},
		{"hostkarma.junkemailfilter.com", "127.0.0.3", "clean", "yellow"},
		{"hostkarma.junkemailfilter.com", "127.0.0.4", "clean", "brown"},
		{"hostkarma.junkemailfilter.com", "127.0.0.5", "clean", "nobl"},
		{"hostkarma.junkemailfilter.com", "127.0.0.9", "listed", ""},
		{"hostkarma.junkemailfilter.com", "nope", "listed", ""},
		{"z.mailspike.net", "127.0.0.2", "listed", "spam wave"},
		{"z.mailspike.net", "127.0.0.10", "listed", ""},
		{"z.mailspike.net", "nope", "listed", ""},
		{"rep.mailspike.net", "127.0.0.10", "listed", "L5"},
		{"rep.mailspike.net", "127.0.0.11", "listed", "L4"},
		{"rep.mailspike.net", "127.0.0.12", "listed", "L3"},
		{"rep.mailspike.net", "127.0.0.13", "clean", "L2"},
		{"rep.mailspike.net", "127.0.0.14", "clean", "L1"},
		{"rep.mailspike.net", "127.0.0.15", "clean", "neutral"},
		{"rep.mailspike.net", "127.0.0.16", "clean", "H1"},
		{"rep.mailspike.net", "127.0.0.17", "clean", "H2"},
		{"rep.mailspike.net", "127.0.0.18", "clean", "H3"},
		{"rep.mailspike.net", "127.0.0.19", "clean", "H4"},
		{"rep.mailspike.net", "127.0.0.20", "clean", "H5"},
		{"rep.mailspike.net", "127.0.0.21", "listed", ""},
		{"bl.mailspike.net", "127.0.0.12", "listed", "L3"},
		{"bl.score.senderscore.com", "127.0.0.31", "listed", "botnet, no auth, pristine, suspect attachments, sender score"},
		{"bl.score.senderscore.com", "203.0.113.1", "listed", ""},
		{"bl.score.senderscore.com", "nope", "listed", ""},
	}
	for _, tc := range cases {
		status, note := Apply(tc.zone, "listed", tc.code)
		if status != tc.status || note != tc.note {
			t.Fatalf("%s %s = %q %q, want %q %q", tc.zone, tc.code, status, note, tc.status, tc.note)
		}
	}
}

func TestAbusixDecodesReturnCodes(t *testing.T) {
	cases := []struct {
		zone   string
		code   string
		status string
		note   string
	}{
		{"black.mail.abusix.zone", "127.0.0.2", "listed", "trap"},
		{"black.mail.abusix.zone", "127.0.0.3", "listed", "low reputation"},
		{"black.mail.abusix.zone", "127.0.0.200", "listed", "manual"},
		{"exploit.mail.abusix.zone", "127.0.0.4", "listed", "exploit"},
		{"authbl.mail.abusix.zone", "127.0.0.4", "listed", "exploit"},
		{"dynamic.mail.abusix.zone", "127.0.0.11", "listed", "generic reverse DNS"},
		{"dynamic.mail.abusix.zone", "127.0.0.12", "listed", "no reverse DNS"},
		{"dblack.mail.abusix.zone", "127.0.1.1", "listed", "message body"},
		{"dblack.mail.abusix.zone", "127.0.1.2", "listed", "new domain"},
		{"dblack.mail.abusix.zone", "127.0.1.3", "listed", "short link"},
		{"Black.mail.abusix.zone.", "127.0.0.2", "listed", "trap"},
		{"black.mail.abusix.zone", "127.0.0.9", "listed", ""},
		{"black.mail.abusix.zone", "127.0.2.1", "listed", ""},
		{"black.mail.abusix.zone", "127.255.255.254", "error", ""},
		{"black.mail.abusix.zone", "nope", "listed", ""},
		{"zen.spamhaus.org", "127.0.0.2", "listed", ""},
	}
	for _, tc := range cases {
		status, note := Apply(tc.zone, tc.status, tc.code)
		if status != tc.status || note != tc.note || Note(tc.zone, tc.code) != tc.note {
			t.Fatalf("%s %s = %q %q, want %q %q", tc.zone, tc.code, status, note, tc.status, tc.note)
		}
	}
}

func TestURIBLDecodesEveryBit(t *testing.T) {
	bits := []struct {
		bit  int
		name string
	}{
		{2, "black"},
		{4, "grey"},
		{8, "red"},
	}
	cases := []struct {
		octet  int
		status string
		note   string
	}{
		{0, "listed", ""},
		{1, "error", "query blocked"},
		{14, "listed", "black, grey, red"},
		{16, "listed", ""},
	}
	for _, bit := range bits {
		cases = append(cases, struct {
			octet  int
			status string
			note   string
		}{bit.bit, "listed", bit.name})
		cases = append(cases, struct {
			octet  int
			status string
			note   string
		}{bit.bit | 1, "listed", bit.name})
	}
	for i, left := range bits {
		for _, right := range bits[i+1:] {
			cases = append(cases, struct {
				octet  int
				status string
				note   string
			}{left.bit | right.bit, "listed", left.name + ", " + right.name})
		}
	}

	for _, zone := range []string{"multi.uribl.com", "black.uribl.com", " Black.URIBL.com. "} {
		for _, tc := range cases {
			code := "127.0.0." + strconv.Itoa(tc.octet)
			t.Run(zone+"/"+code, func(t *testing.T) {
				status, note := Apply(zone, "listed", code)
				if status != tc.status || note != tc.note || Note(zone, code) != tc.note {
					t.Fatalf("status %q note %q, want %q %q", status, note, tc.status, tc.note)
				}
			})
		}
	}

	for _, code := range []string{"127.0.1.2", "127.255.255.1", "127.1.0.2", "203.0.113.2", "2001:db8::2", "", "nope"} {
		if status, note := Apply("multi.uribl.com", "listed", code); status != "listed" || note != "" {
			t.Fatalf("%s = %q %q", code, status, note)
		}
	}
	if status, note := Apply("dbl.spamhaus.org", "listed", "127.0.0.1"); status != "error" || note != "query blocked" {
		t.Fatalf("dbl blocked = %q %q", status, note)
	}
}

func TestSURBLDecodesEveryBit(t *testing.T) {
	bits := []struct {
		bit  int
		name string
	}{
		{4, "DM"},
		{8, "PH"},
		{16, "MW"},
		{32, "CT"},
		{64, "ABUSE"},
		{128, "CR"},
	}
	for _, bit := range bits {
		code := fmt.Sprintf("127.0.0.%d", bit.bit)
		status, note := Apply("multi.surbl.org", "listed", code)
		if status != "listed" || note != bit.name {
			t.Fatalf("%s = %q %q", code, status, note)
		}
		withBlock := fmt.Sprintf("127.0.0.%d", bit.bit|1)
		status, note = Apply("multi.surbl.org", "listed", withBlock)
		if status != "listed" || note != bit.name {
			t.Fatalf("%s = %q %q", withBlock, status, note)
		}
	}

	var names []string
	sum := 0
	for i, left := range bits {
		names = append(names, left.name)
		sum |= left.bit
		for _, right := range bits[i+1:] {
			code := fmt.Sprintf("127.0.0.%d", left.bit|right.bit)
			status, note := Apply("multi.surbl.org", "listed", code)
			if status != "listed" || note != left.name+", "+right.name {
				t.Fatalf("%s = %q %q", code, status, note)
			}
		}
	}
	if status, note := Apply("multi.surbl.org", "listed", fmt.Sprintf("127.0.0.%d", sum)); status != "listed" || note != strings.Join(names, ", ") {
		t.Fatalf("all lists = %q %q", status, note)
	}

	known := []struct {
		code   string
		status string
		note   string
	}{
		{"127.0.0.1", "error", "query blocked"},
		{"127.0.0.2", "listed", ""},
		{"127.0.0.3", "error", "query blocked"},
		{"127.0.0.6", "listed", "DM"},
		{"127.0.0.80", "listed", "MW, ABUSE"},
		{"127.0.0.126", "listed", "DM, PH, MW, CT, ABUSE"},
		{"127.0.0.254", "listed", "DM, PH, MW, CT, ABUSE, CR"},
		{"127.9.4.16", "listed", "MW"},
		{"127.255.255.16", "error", ""},
		{"127.255.255.8", "error", ""},
		{"203.0.113.8", "listed", ""},
	}
	for _, tc := range known {
		status, note := Apply(" Multi.SURBL.org. ", "listed", tc.code)
		if tc.code == "127.255.255.16" || tc.code == "127.255.255.8" {
			status, note = Apply("multi.surbl.org", "error", tc.code)
		}
		if status != tc.status || note != tc.note || Note("multi.surbl.org", tc.code) != tc.note {
			t.Fatalf("%s = %q %q, want %q %q", tc.code, status, note, tc.status, tc.note)
		}
	}
}
