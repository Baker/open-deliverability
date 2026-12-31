package dnsbl

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync/atomic"

	"github.com/miekg/dns"
)

var errInvalidDNSName = errors.New("invalid dns name")

func blocklistFQDN(host string) string {
	if !strings.HasSuffix(host, ".") {
		host += "."
	}
	return host
}

func recordFQDN(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "."
	}
	if !strings.HasSuffix(name, ".") {
		name += "."
	}
	return name
}

func validateRecordQName(name string) error {
	fq := recordFQDN(name)
	if fq == "." {
		return errInvalidDNSName
	}
	if _, ok := dns.IsDomainName(fq); !ok {
		return errInvalidDNSName
	}
	return nil
}

func ptrQName(addr netip.Addr) (string, error) {
	rev, err := reverseIP(addr.Unmap())
	if err != nil {
		return "", err
	}
	if addr.Is4() {
		return rev + ".in-addr.arpa.", nil
	}
	return rev + ".ip6.arpa.", nil
}

func outcomeFromExchange(msg *dns.Msg, err error) (Outcome, error) {
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return OutcomeTimeout, err
		}
		if errors.Is(err, errInvalidDNSName) {
			return OutcomeError, err
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return OutcomeTimeout, err
		}
		return OutcomeError, err
	}
	if msg == nil {
		return OutcomeError, errors.New("dns: empty response")
	}
	switch msg.Rcode {
	case dns.RcodeSuccess:
		if len(msg.Answer) == 0 {
			return OutcomeNoData, nil
		}
		return OutcomeOK, nil
	case dns.RcodeNameError:
		return OutcomeNXDomain, nil
	default:
		return OutcomeError, fmt.Errorf("dns: rcode %s", dns.RcodeToString[msg.Rcode])
	}
}

func nameserversForRecords() []string {
	if servers := configuredNameservers(); len(servers) > 0 {
		return servers
	}
	return allNameserversIn("/run/systemd/resolve/resolv.conf", "/etc/resolv.conf")
}

func allNameserversIn(paths ...string) []string {
	for _, path := range paths {
		servers, err := readAllNameservers(path)
		if err != nil || len(servers) == 0 {
			continue
		}
		return servers
	}
	return nil
}

func readAllNameservers(path string) ([]string, error) {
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
		if _, err := netip.ParseAddr(fields[1]); err != nil {
			continue
		}
		servers = append(servers, fields[1])
	}
	return servers, scanner.Err()
}

func exchangeRecord(ctx context.Context, qname string, qtype uint16) (*dns.Msg, error) {
	if err := validateRecordQName(qname); err != nil {
		return nil, err
	}
	name := recordFQDN(qname)
	servers := nameserversForRecords()
	if len(servers) == 0 {
		return nil, errors.New("dns: no nameserver configured")
	}

	msg := new(dns.Msg)
	msg.SetQuestion(name, qtype)
	msg.RecursionDesired = true

	client := &dns.Client{Timeout: recordLookupTimeout}
	var spin atomic.Uint64
	var lastErr error
	for range servers {
		server := servers[(spin.Add(1)-1)%uint64(len(servers))]
		addr := nameserverDialAddr(server)
		reply, _, err := client.ExchangeContext(ctx, msg, addr)
		if err == nil {
			return reply, nil
		}
		lastErr = nameUplink(err, []string{server})
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, lastErr
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, lastErr
		}
	}
	return nil, lastErr
}
