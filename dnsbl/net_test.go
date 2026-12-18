package dnsbl

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfiguredNameserverPrefersTheOverride(t *testing.T) {
	t.Setenv("DNSBL_NAMESERVER", "127.0.0.1:5353")
	got := configuredNameservers()
	if len(got) != 1 || got[0] != "127.0.0.1:5353" {
		t.Fatalf("override = %v", got)
	}
	if nameserverDialAddr(got[0]) != "127.0.0.1:5353" {
		t.Fatalf("dial = %s", nameserverDialAddr(got[0]))
	}
	if nameserverDialAddr("192.168.1.202") != "192.168.1.202:53" {
		t.Fatalf("uplink dial = %s", nameserverDialAddr("192.168.1.202"))
	}

	t.Setenv("DNSBL_NAMESERVER", "")
	got = configuredNameservers()
	for _, server := range got {
		if server == "127.0.0.1:5353" {
			t.Fatalf("empty override still used the stub: %v", got)
		}
	}
}

func TestLookupUsesTheConfiguredNameserver(t *testing.T) {
	server := startTestDNS(t)
	t.Setenv("DNSBL_NAMESERVER", server)

	addrs, err := (Net{}).Lookup(context.Background(), "10.113.0.203.zen.spamhaus.org")
	if err != nil || len(addrs) != 1 || addrs[0].String() != "127.0.0.2" {
		t.Fatalf("listed = %v err=%v", addrs, err)
	}
	_, err = (Net{}).Lookup(context.Background(), "10.113.0.203.bl.spamcop.net")
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) || !dnsErr.IsNotFound {
		t.Fatalf("clean = %v", err)
	}
}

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

func startTestDNS(t *testing.T) string {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	go func() {
		buf := make([]byte, 512)
		for {
			n, addr, err := conn.ReadFromUDP(buf)
			if err != nil {
				return
			}
			reply := answerTestDNS(buf[:n])
			if reply != nil {
				_, _ = conn.WriteToUDP(reply, addr)
			}
		}
	}()
	return conn.LocalAddr().String()
}

func answerTestDNS(query []byte) []byte {
	if len(query) < 12 {
		return nil
	}
	name, rest := readDNSName(query[12:])
	if rest < 4 {
		return nil
	}
	listed := strings.EqualFold(name, "10.113.0.203.zen.spamhaus.org")
	reply := make([]byte, 0, 512)
	reply = append(reply, query[:2]...)
	reply = append(reply, 0x81, 0x80)
	if !listed {
		reply[3] = 0x83
	}
	reply = append(reply, query[4:6]...)
	if listed {
		reply = append(reply, 0x00, 0x01)
	} else {
		reply = append(reply, 0x00, 0x00)
	}
	reply = append(reply, 0x00, 0x00, 0x00, 0x00)
	questionEnd := 12 + (len(query[12:]) - rest) + 4
	reply = append(reply, query[12:questionEnd]...)
	if !listed {
		return reply
	}
	reply = append(reply, 0xc0, 0x0c, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x3c, 0x00, 0x04, 127, 0, 0, 2)
	return reply
}

func readDNSName(packet []byte) (string, int) {
	var labels []string
	i := 0
	for i < len(packet) {
		n := int(packet[i])
		i++
		if n == 0 {
			return strings.Join(labels, "."), len(packet) - i
		}
		if i+n > len(packet) {
			return "", 0
		}
		labels = append(labels, string(packet[i:i+n]))
		i += n
	}
	return "", 0
}
