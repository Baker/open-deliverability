package commands

import (
	"context"
	"net/netip"
	"testing"

	"app/dnsbl"
)

func TestBuildS5DemoRecordLookup(t *testing.T) {
	l := buildS5DemoRecordLookup()
	if l.ptr["93.184.216.34"].Names == nil {
		t.Fatal("expected confirmed PTR fixture")
	}
	if len(l.a) < 3 {
		t.Fatalf("a records %#v", l.a)
	}
}

func TestS5DemoRecordLookupMethods(t *testing.T) {
	l := buildS5DemoRecordLookup()
	ctx := context.Background()
	if len(l.LookupPTR(ctx, netip.MustParseAddr("93.184.216.34")).Names) == 0 {
		t.Fatal("ptr")
	}
	if len(l.LookupA(ctx, "mail.example.com").Addrs) == 0 {
		t.Fatal("a")
	}
	if len(l.LookupAAAA(ctx, "mail6.example.com").Addrs) == 0 {
		t.Fatal("aaaa")
	}
	if l.LookupMX(ctx, "x").Records != nil {
		t.Fatal("mx")
	}
	if l.LookupTXT(ctx, "x").Records != nil {
		t.Fatal("txt")
	}
}

func TestMergeAAnswers(t *testing.T) {
	out := mergeAAnswers(map[string]dnsbl.AAnswer{"a": {}}, map[string]dnsbl.AAnswer{"b": {}})
	if len(out) != 2 {
		t.Fatal(out)
	}
}

func TestDevSendingIPS5DemoMeta(t *testing.T) {
	var c DevSendingIPS5Demo
	if c.Name() != "dev:sending-ip-s5-demo" {
		t.Fatalf("name = %q", c.Name())
	}
	if c.Description() == "" {
		t.Fatal("description empty")
	}
}
