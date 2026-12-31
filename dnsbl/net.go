package dnsbl

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// servfailRetry is one more attempt after a fast SERVFAIL. A timeout is not
// retried: the check context only lasts a few seconds.
const servfailRetry = 200 * time.Millisecond

// Net looks up blocklist names through the machine's uplink resolver.
// systemd-resolved's stub returns SERVFAIL once a sweep has a few hundred
// queries in flight, and a public resolver makes Spamhaus answer 127.255.255.254.
type Net struct {
	lookup     func(context.Context, string) ([]netip.Addr, error)
	retryAfter time.Duration
}

func (n Net) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	lookup := n.lookup
	if lookup == nil {
		lookup = lookupUplink
	}
	addrs, err := lookup(ctx, host)
	if !retryable(err) || ctx.Err() != nil {
		return addrs, err
	}
	delay := n.retryAfter
	if delay == 0 && n.lookup == nil {
		delay = servfailRetry
	}
	if delay > 0 {
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, err
		case <-timer.C:
		}
	}
	return lookup(ctx, host)
}

func lookupUplink(ctx context.Context, host string) ([]netip.Addr, error) {
	// An A record is the only DNSBL answer. The trailing dot keeps the search domain from adding more queries.
	host = blocklistFQDN(host)
	resolver, servers := uplinkResolver()
	addrs, err := resolver.LookupNetIP(ctx, "ip4", host)
	return addrs, nameUplink(err, servers)
}

func uplinkResolver() (*net.Resolver, []string) {
	servers := configuredNameservers()
	return uplinkResolverFrom(servers), servers
}

func uplinkResolverFrom(servers []string) *net.Resolver {
	if len(servers) == 0 {
		return net.DefaultResolver
	}
	return &net.Resolver{PreferGo: true, Dial: dialNameservers(servers)}
}

// nameUplink replaces the stub address Go copies from resolv.conf. Dial never contacted that address.
func nameUplink(err error, servers []string) error {
	if err == nil || len(servers) == 0 {
		return err
	}
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) {
		return err
	}
	rewritten := *dnsErr
	if len(servers) == 1 {
		rewritten.Server = nameserverDialAddr(servers[0])
		return &rewritten
	}
	named := make([]string, len(servers))
	for i, server := range servers {
		named[i] = nameserverDialAddr(server)
	}
	rewritten.Server = strings.Join(named, ", ")
	return &rewritten
}

func dialNameservers(servers []string) func(context.Context, string, string) (net.Conn, error) {
	var next atomic.Uint64
	return func(ctx context.Context, network, _ string) (net.Conn, error) {
		server := servers[(next.Add(1)-1)%uint64(len(servers))]
		return (&net.Dialer{}).DialContext(ctx, network, nameserverDialAddr(server))
	}
}

func configuredNameservers() []string {
	override := strings.TrimSpace(os.Getenv("DNSBL_NAMESERVER"))
	if override != "" {
		return []string{override}
	}
	return nameserversIn("/run/systemd/resolve/resolv.conf", "/etc/resolv.conf")
}

func nameserverDialAddr(server string) string {
	if host, port, err := net.SplitHostPort(server); err == nil && host != "" && port != "" {
		return net.JoinHostPort(host, port)
	}
	return net.JoinHostPort(server, "53")
}

func nameserversIn(paths ...string) []string {
	for _, path := range paths {
		servers, err := readNameservers(path)
		if err != nil || len(servers) == 0 {
			continue
		}
		return servers
	}
	return nil
}

func readNameservers(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var servers []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || fields[0] != "nameserver" {
			continue
		}
		addr, err := netip.ParseAddr(fields[1])
		if err != nil || stubResolver(addr) {
			continue
		}
		servers = append(servers, addr.String())
	}
	return servers, scanner.Err()
}

func stubResolver(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.Is4() {
		return false
	}
	ip := addr.As4()
	return ip == [4]byte{127, 0, 0, 53} || ip == [4]byte{127, 0, 0, 54}
}

func retryable(err error) bool {
	if err == nil {
		return false
	}
	var dnsErr *net.DNSError
	if !errors.As(err, &dnsErr) {
		return false
	}
	return dnsErr.IsTemporary && !dnsErr.IsTimeout && !dnsErr.IsNotFound
}
