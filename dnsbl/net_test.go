package dnsbl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNameserversPreferTheUplink(t *testing.T) {
	dir := t.TempDir()
	uplink := filepath.Join(dir, "uplink.conf")
	system := filepath.Join(dir, "system.conf")
	writeResolv(t, uplink, "# uplink\nnameserver 127.0.0.53\nnameserver 192.168.1.202\nnameserver 2001:db8::53\n")
	writeResolv(t, system, "nameserver 8.8.8.8\n")

	got := nameserversIn(uplink, system)
	want := []string{"192.168.1.202", "2001:db8::53"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("nameservers = %v", got)
	}

	got = nameserversIn(filepath.Join(dir, "missing.conf"), system)
	if len(got) != 1 || got[0] != "8.8.8.8" {
		t.Fatalf("fallback nameservers = %v", got)
	}

	writeResolv(t, system, "nameserver 127.0.0.54\nnameserver ::ffff:127.0.0.53\n")
	if got = nameserversIn(filepath.Join(dir, "missing.conf"), system); len(got) != 0 {
		t.Fatalf("stub nameservers = %v", got)
	}
}

func TestUplinkErrorNamesTheServerWeAsked(t *testing.T) {
	err := nameUplink(&net.DNSError{
		Err:         "server misbehaving",
		Name:        "zen.spamhaus.org.",
		Server:      "127.0.0.53:53",
		IsTemporary: true,
	}, []string{"192.168.1.202"})
	got := err.Error()
	want := "lookup zen.spamhaus.org. on 192.168.1.202:53: server misbehaving"
	if got != want {
		t.Fatalf("error = %s", got)
	}
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsTemporary {
		t.Fatalf("error = %#v", err)
	}
}

func TestLookupRetriesATemporaryFailure(t *testing.T) {
	calls := 0
	resolver := Net{lookup: func(context.Context, string) ([]netip.Addr, error) {
		calls++
		if calls == 1 {
			return nil, &net.DNSError{Err: "server misbehaving", IsTemporary: true}
		}
		return []netip.Addr{netip.MustParseAddr("127.0.0.2")}, nil
	}}

	addrs, err := resolver.Lookup(context.Background(), "zen.spamhaus.org")
	if err != nil || len(addrs) != 1 || calls != 2 {
		t.Fatalf("addrs=%v calls=%d err=%v", addrs, calls, err)
	}
}

func TestLookupDoesNotRetryADefinitiveAnswer(t *testing.T) {
	for _, err := range []error{
		&net.DNSError{Err: "no such host", IsNotFound: true},
		&net.DNSError{Err: "timeout", IsTimeout: true, IsTemporary: true},
	} {
		calls := 0
		resolver := Net{lookup: func(context.Context, string) ([]netip.Addr, error) {
			calls++
			return nil, err
		}}
		if _, got := resolver.Lookup(context.Background(), "zen.spamhaus.org"); got != err || calls != 1 {
			t.Fatalf("err=%v calls=%d", got, calls)
		}
	}
}

func TestLookupStopsWhenTheContextEnds(t *testing.T) {
	calls := 0
	resolver := Net{
		lookup: func(context.Context, string) ([]netip.Addr, error) {
			calls++
			return nil, &net.DNSError{Err: "server misbehaving", IsTemporary: true}
		},
		retryAfter: time.Second,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := resolver.Lookup(ctx, "zen.spamhaus.org"); err == nil || calls != 1 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}

func writeResolv(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
