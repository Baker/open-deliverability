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
	"time"

	"github.com/miekg/dns"
)

const ednsUDPSize = 1232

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
	unmapped := addr.Unmap()
	rev, err := reverseIP(unmapped)
	if err != nil {
		return "", err
	}
	if unmapped.Is4() {
		return rev + ".in-addr.arpa.", nil
	}
	return rev + ".ip6.arpa.", nil
}

func answerHasQType(msg *dns.Msg, qtype uint16) bool {
	for _, rr := range msg.Answer {
		if rr.Header().Rrtype == qtype {
			return true
		}
	}
	return false
}

func outcomeFromExchange(msg *dns.Msg, qtype uint16, err error) (Outcome, error) {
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
		if len(msg.Answer) == 0 || !answerHasQType(msg, qtype) {
			return OutcomeNoData, nil
		}
		return OutcomeOK, nil
	case dns.RcodeNameError:
		return OutcomeNXDomain, nil
	default:
		return OutcomeError, fmt.Errorf("dns: rcode %s", dns.RcodeToString[msg.Rcode])
	}
}

// nameserversForRecords returns uplink nameservers for record lookups. When no
// uplink line is present it matches configuredNameservers first (stub omitted,
// same as blocklist). Unlike blocklist Net, which falls back to Go's
// DefaultResolver, miekg/dns needs an explicit dial target, so the last resort
// includes stub addresses from resolv.conf.
func nameserversForRecords() []string {
	if servers := configuredNameservers(); len(servers) > 0 {
		return servers
	}
	if servers := nameserversIn("/run/systemd/resolve/resolv.conf", "/etc/resolv.conf"); len(servers) > 0 {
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

func validateDNSReply(query, reply *dns.Msg) error {
	if reply == nil {
		return errors.New("dns: empty response")
	}
	if reply.Id != query.Id {
		return fmt.Errorf("dns: reply id mismatch: got %d want %d", reply.Id, query.Id)
	}
	if len(query.Question) == 0 {
		return errors.New("dns: query has no question")
	}
	if len(reply.Question) == 0 {
		return errors.New("dns: reply has no question")
	}
	q := query.Question[0]
	r := reply.Question[0]
	if !strings.EqualFold(q.Name, r.Name) || q.Qtype != r.Qtype || q.Qclass != r.Qclass {
		return fmt.Errorf("dns: reply question mismatch")
	}
	return nil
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
	msg.SetEdns0(ednsUDPSize, false)
	return exchangeRecordWithServers(ctx, msg, servers)
}

func exchangeRecordWithServers(ctx context.Context, msg *dns.Msg, servers []string) (*dns.Msg, error) {
	if len(servers) == 0 {
		return nil, errors.New("dns: no nameserver configured")
	}

	var spin atomic.Uint64
	var lastErr error
	var lastReply *dns.Msg

	for range servers {
		server := servers[(spin.Add(1)-1)%uint64(len(servers))]
		addr := nameserverDialAddr(server)
		reply, err := exchangeAtNameserver(ctx, msg, addr)
		if err != nil {
			lastErr = nameUplink(err, []string{server})
			if errors.Is(err, context.DeadlineExceeded) {
				return nil, lastErr
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				return nil, lastErr
			}
			continue
		}
		if reply.Rcode == dns.RcodeServerFailure {
			lastReply = reply
			lastErr = fmt.Errorf("dns: rcode %s", dns.RcodeToString[dns.RcodeServerFailure])
			continue
		}
		return reply, nil
	}
	if lastReply != nil {
		return lastReply, nil
	}
	return nil, lastErr
}

func exchangeAtNameserver(ctx context.Context, msg *dns.Msg, addr string) (*dns.Msg, error) {
	timeout := recordLookupTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 && remaining < timeout {
			timeout = remaining
		}
	}

	clientUDP := &dns.Client{Timeout: timeout, Net: "udp"}
	reply, _, err := clientUDP.ExchangeContext(ctx, msg, addr)
	if err != nil {
		return nil, err
	}
	if err := validateDNSReply(msg, reply); err != nil {
		return nil, err
	}
	if !reply.Truncated {
		return reply, nil
	}

	clientTCP := &dns.Client{Timeout: timeout, Net: "tcp"}
	reply, _, err = clientTCP.ExchangeContext(ctx, msg, addr)
	if err != nil {
		return nil, err
	}
	if err := validateDNSReply(msg, reply); err != nil {
		return nil, err
	}
	if reply.Truncated {
		return nil, errors.New("dns: truncated reply")
	}
	return reply, nil
}
