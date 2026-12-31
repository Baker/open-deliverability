//go:build ignore

// Emit JSON result blobs for M4 PR screenshots using the real FCrDNS checker against a local DNS stub.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"sync"

	"github.com/miekg/dns"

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

type seedDNSStub struct {
	mu      sync.Mutex
	replies map[string]dnsReply
}

type dnsReply struct {
	rcode   int
	answers []dns.RR
}

func (s *seedDNSStub) key(qname string, qtype uint16) string {
	return strings.ToLower(qname) + "/" + dns.TypeToString[qtype]
}

func (s *seedDNSStub) set(qname string, qtype uint16, reply dnsReply) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.replies == nil {
		s.replies = map[string]dnsReply{}
	}
	s.replies[s.key(qname, qtype)] = reply
}

func (s *seedDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	s.mu.Lock()
	reply, ok := s.replies[s.key(req.Question[0].Name, req.Question[0].Qtype)]
	s.mu.Unlock()
	m := new(dns.Msg)
	m.SetReply(req)
	if !ok {
		m.Rcode = dns.RcodeSuccess
		_ = w.WriteMsg(m)
		return
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
	if len(reply.answers) >= 8 && w.RemoteAddr().Network() == "udp" {
		m.Truncated = true
		m.Answer = nil
	}
	_ = w.WriteMsg(m)
}

func startSeedDNS(stub *seedDNSStub) string {
	udpConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		panic(err)
	}
	port := udpConn.LocalAddr().(*net.UDPAddr).Port
	tcpListener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
	if err != nil {
		panic(err)
	}
	handler := dns.HandlerFunc(stub.serveDNS)
	udpSrv := &dns.Server{PacketConn: udpConn, Handler: handler}
	tcpSrv := &dns.Server{Listener: tcpListener, Handler: handler}
	go func() { _ = udpSrv.ActivateAndServe() }()
	go func() { _ = tcpSrv.ActivateAndServe() }()
	return net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
}

func mustAddr(s string) netip.Addr { return netip.MustParseAddr(s) }

func ptrZone(addr netip.Addr) string {
	zone, err := dnsbl.PTRZone(addr)
	if err != nil {
		panic(err)
	}
	return dns.CanonicalName(zone)
}

func fqdn(host string) string { return dns.CanonicalName(host) }

func aRecord(zone string, ip netip.Addr) dnsReply {
	ipv4 := ip.Unmap().As4()
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   ipv4[:],
		}},
	}
}

func aaaaRecord(zone string, ip netip.Addr) dnsReply {
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: zone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
			AAAA: ip.AsSlice(),
		}},
	}
}

func ptrRecord(zone, target string) dnsReply {
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: fqdn(target),
		}},
	}
}

func multiPtrRecord(zone string, targets []string) dnsReply {
	answers := make([]dns.RR, 0, len(targets))
	for _, t := range targets {
		answers = append(answers, &dns.PTR{
			Hdr: dns.RR_Header{Name: zone, Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: fqdn(t),
		})
	}
	return dnsReply{rcode: dns.RcodeSuccess, answers: answers}
}

func row(addr netip.Addr, got dnsbl.FCrDNSResult) json.RawMessage {
	stored := models.IPReverseDNSResultFrom(addr, got)
	b, err := json.Marshal(stored)
	if err != nil {
		panic(err)
	}
	return b
}

func check(ctx context.Context, lookup dnsbl.RecordLookup, ip netip.Addr) dnsbl.FCrDNSResult {
	return dnsbl.ForwardConfirmedReverseDNS(ctx, lookup, ip)
}

func sceneFromCheck(file, kind, address, label string, addr netip.Addr, got dnsbl.FCrDNSResult) scene {
	return scene{File: file, IP: ipSpec{Kind: kind, Address: address, Label: label}, Row: row(addr, got)}
}

func configureFixtures(stub *seedDNSStub) {
	// IPv4 confirmed
	ip := mustAddr("93.184.216.11")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "mail-confirmed.example.com"))
	stub.set(fqdn("mail-confirmed.example.com"), dns.TypeA, aRecord(fqdn("mail-confirmed.example.com"), ip))

	// missing
	ip = mustAddr("93.184.216.12")
	stub.set(ptrZone(ip), dns.TypePTR, dnsReply{rcode: dns.RcodeNameError})

	// mismatch
	ip = mustAddr("93.184.216.13")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "mail-mismatch.example.com"))
	stub.set(fqdn("mail-mismatch.example.com"), dns.TypeA, aRecord(fqdn("mail-mismatch.example.com"), mustAddr("93.184.216.99")))

	// PTR error
	ip = mustAddr("93.184.216.14")
	stub.set(ptrZone(ip), dns.TypePTR, dnsReply{rcode: dns.RcodeServerFailure})

	// partial lists (unique PTR names per scene so forward zones do not collide)
	for _, suffix := range []struct {
		ip    string
		tag   string
		match bool
	}{
		{"93.184.216.15", "v4", false},
		{"93.184.216.16", "v4ok", true},
	} {
		monitor := mustAddr(suffix.ip)
		wrong := mustAddr("93.184.216.99")
		var targets []string
		for i := range 12 {
			targets = append(targets, fmt.Sprintf("ptr-%s-%d.example.com", suffix.tag, i))
		}
		stub.set(ptrZone(monitor), dns.TypePTR, multiPtrRecord(ptrZone(monitor), targets))
		for i := range 12 {
			name := fmt.Sprintf("ptr-%s-%d.example.com", suffix.tag, i)
			zone := fqdn(name)
			target := wrong
			if suffix.match && i == 0 {
				target = monitor
			}
			if !suffix.match && i >= 10 {
				target = monitor // unchecked names would forward-confirm
			}
			stub.set(zone, dns.TypeA, aRecord(zone, target))
		}
	}

	// root PTR only
	ip = mustAddr("93.184.216.17")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "."))

	// IPv4-mapped confirmed
	ip = mustAddr("93.184.216.20")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "mail-mapped.example.com"))
	stub.set(fqdn("mail-mapped.example.com"), dns.TypeA, aRecord(fqdn("mail-mapped.example.com"), ip))

	// IPv6 confirmed
	v6 := mustAddr("2606:4700::11")
	stub.set(ptrZone(v6), dns.TypePTR, ptrRecord(ptrZone(v6), "v6-confirmed.example.com"))
	stub.set(fqdn("v6-confirmed.example.com"), dns.TypeAAAA, aaaaRecord(fqdn("v6-confirmed.example.com"), v6))

	v6 = mustAddr("2606:4700::12")
	stub.set(ptrZone(v6), dns.TypePTR, dnsReply{rcode: dns.RcodeNameError})

	v6 = mustAddr("2606:4700::13")
	stub.set(ptrZone(v6), dns.TypePTR, ptrRecord(ptrZone(v6), "v6-mismatch.example.com"))
	stub.set(fqdn("v6-mismatch.example.com"), dns.TypeAAAA, aaaaRecord(fqdn("v6-mismatch.example.com"), mustAddr("2606:4700::99")))

	for _, suffix := range []struct {
		ip    string
		tag   string
		match bool
	}{
		{"2606:4700::15", "v6ok", true},
		{"2606:4700::16", "v6", false},
	} {
		monitor := mustAddr(suffix.ip)
		wrong := mustAddr("2606:4700::99")
		var targets []string
		for i := range 12 {
			targets = append(targets, fmt.Sprintf("ptr-%s-%d.example.com", suffix.tag, i))
		}
		stub.set(ptrZone(monitor), dns.TypePTR, multiPtrRecord(ptrZone(monitor), targets))
		for i := range 12 {
			name := fmt.Sprintf("ptr-%s-%d.example.com", suffix.tag, i)
			zone := fqdn(name)
			target := wrong
			if suffix.match && i == 0 {
				target = monitor
			}
			if !suffix.match && i >= 10 {
				target = monitor
			}
			stub.set(zone, dns.TypeAAAA, aaaaRecord(zone, target))
		}
	}

	v6 = mustAddr("2606:4700::14")
	stub.set(ptrZone(v6), dns.TypePTR, dnsReply{rcode: dns.RcodeRefused})

	ip = mustAddr("93.184.216.21")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "mail-servfail.example.com"))
	stub.set(fqdn("mail-servfail.example.com"), dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})

	ip = mustAddr("93.184.216.22")
	stub.set(ptrZone(ip), dns.TypePTR, multiPtrRecord(ptrZone(ip), []string{"mail-bad-fwd.example.com", "mail-good-fwd.example.com"}))
	stub.set(fqdn("mail-bad-fwd.example.com"), dns.TypeA, dnsReply{rcode: dns.RcodeServerFailure})
	stub.set(fqdn("mail-good-fwd.example.com"), dns.TypeA, aRecord(fqdn("mail-good-fwd.example.com"), ip))

	ip = mustAddr("93.184.216.23")
	stub.set(ptrZone(ip), dns.TypePTR, ptrRecord(ptrZone(ip), "aaaa-only.example.com"))
	stub.set(fqdn("aaaa-only.example.com"), dns.TypeA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(fqdn("aaaa-only.example.com"), dns.TypeAAAA, aaaaRecord(fqdn("aaaa-only.example.com"), mustAddr("2606:4700::23")))

	ip = mustAddr("93.184.216.24")
	stub.set(ptrZone(ip), dns.TypePTR, multiPtrRecord(ptrZone(ip), []string{".", "mail-root-ok.example.com"}))
	stub.set(fqdn("mail-root-ok.example.com"), dns.TypeA, aRecord(fqdn("mail-root-ok.example.com"), ip))

	v6 = mustAddr("2606:4700::21")
	stub.set(ptrZone(v6), dns.TypePTR, ptrRecord(ptrZone(v6), "a-only.example.com"))
	stub.set(fqdn("a-only.example.com"), dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
	stub.set(fqdn("a-only.example.com"), dns.TypeA, aRecord(fqdn("a-only.example.com"), mustAddr("93.184.216.99")))
}

func main() {
	stub := &seedDNSStub{}
	server := startSeedDNS(stub)
	_ = os.Setenv("DNSBL_NAMESERVER", server)
	configureFixtures(stub)

	ctx := context.Background()
	lookup := dnsbl.RecordNet{}

	scenes := []scene{
		{File: "never-checked", IP: ipSpec{Kind: "ipv4", Address: "93.184.216.10", Label: "M4 never checked"}, Row: nil},
		sceneFromCheck("forward-confirmed", "ipv4", "93.184.216.11", "M4 confirmed", mustAddr("93.184.216.11"), check(ctx, lookup, mustAddr("93.184.216.11"))),
		sceneFromCheck("missing", "ipv4", "93.184.216.12", "M4 missing", mustAddr("93.184.216.12"), check(ctx, lookup, mustAddr("93.184.216.12"))),
		sceneFromCheck("mismatch", "ipv4", "93.184.216.13", "M4 mismatch", mustAddr("93.184.216.13"), check(ctx, lookup, mustAddr("93.184.216.13"))),
		sceneFromCheck("error", "ipv4", "93.184.216.14", "M4 error", mustAddr("93.184.216.14"), check(ctx, lookup, mustAddr("93.184.216.14"))),
		sceneFromCheck("partial-no-match-ipv4", "ipv4", "93.184.216.15", "M4 partial no match", mustAddr("93.184.216.15"), check(ctx, lookup, mustAddr("93.184.216.15"))),
		sceneFromCheck("partial-truncated-confirmed", "ipv4", "93.184.216.16", "M4 partial confirmed", mustAddr("93.184.216.16"), check(ctx, lookup, mustAddr("93.184.216.16"))),
		sceneFromCheck("skipped-private", "ipv4", "10.0.0.5", "M4 private", mustAddr("10.0.0.5"), check(ctx, lookup, mustAddr("10.0.0.5"))),
		sceneFromCheck("skipped-broadcast", "ipv4", "255.255.255.255", "M4 broadcast", mustAddr("255.255.255.255"), check(ctx, lookup, mustAddr("255.255.255.255"))),
		sceneFromCheck("skipped-ula-ipv6", "ipv6", "fd12::1", "M4 ULA", mustAddr("fd12::1"), check(ctx, lookup, mustAddr("fd12::1"))),
		sceneFromCheck("skipped-64ff9b-ipv6", "ipv6", "64:ff9b:1::1", "M4 64:ff9b skip", mustAddr("64:ff9b:1::1"), check(ctx, lookup, mustAddr("64:ff9b:1::1"))),
		sceneFromCheck("skipped-fec0-ipv6", "ipv6", "fec0::1", "M4 fec0 skip", mustAddr("fec0::1"), check(ctx, lookup, mustAddr("fec0::1"))),
		sceneFromCheck("root-ptr-mismatch", "ipv4", "93.184.216.17", "M4 root PTR", mustAddr("93.184.216.17"), check(ctx, lookup, mustAddr("93.184.216.17"))),
		sceneFromCheck("ipv4-mapped-confirmed", "ipv6", "::ffff:93.184.216.20", "M4 IPv4-mapped ok", mustAddr("::ffff:93.184.216.20"), check(ctx, lookup, mustAddr("::ffff:93.184.216.20"))),
		sceneFromCheck("skipped-ipv4-mapped-private", "ipv6", "::ffff:10.0.0.5", "M4 mapped private", mustAddr("::ffff:10.0.0.5"), check(ctx, lookup, mustAddr("::ffff:10.0.0.5"))),
		sceneFromCheck("skipped-ipv4-translated", "ipv6", "::ffff:0:93.184.216.20", "M4 IPv4 translated", mustAddr("::ffff:0:93.184.216.20"), check(ctx, lookup, mustAddr("::ffff:0:93.184.216.20"))),
		sceneFromCheck("forward-confirmed-ipv6", "ipv6", "2606:4700::11", "M4 v6 confirmed", mustAddr("2606:4700::11"), check(ctx, lookup, mustAddr("2606:4700::11"))),
		sceneFromCheck("missing-ipv6", "ipv6", "2606:4700::12", "M4 v6 missing", mustAddr("2606:4700::12"), check(ctx, lookup, mustAddr("2606:4700::12"))),
		sceneFromCheck("mismatch-ipv6", "ipv6", "2606:4700::13", "M4 v6 mismatch", mustAddr("2606:4700::13"), check(ctx, lookup, mustAddr("2606:4700::13"))),
		sceneFromCheck("partial-truncated-confirmed-ipv6", "ipv6", "2606:4700::15", "M4 v6 partial ok", mustAddr("2606:4700::15"), check(ctx, lookup, mustAddr("2606:4700::15"))),
		sceneFromCheck("partial-no-match-ipv6", "ipv6", "2606:4700::16", "M4 v6 partial no match", mustAddr("2606:4700::16"), check(ctx, lookup, mustAddr("2606:4700::16"))),
		sceneFromCheck("error-ipv6", "ipv6", "2606:4700::14", "M4 v6 error", mustAddr("2606:4700::14"), check(ctx, lookup, mustAddr("2606:4700::14"))),
		sceneFromCheck("skipped-loopback-ipv6", "ipv6", "::1", "M4 loopback", mustAddr("::1"), check(ctx, lookup, mustAddr("::1"))),
		sceneFromCheck("forward-fail-alone", "ipv4", "93.184.216.21", "M4 fwd fail alone", mustAddr("93.184.216.21"), check(ctx, lookup, mustAddr("93.184.216.21"))),
		sceneFromCheck("forward-fail-with-confirm", "ipv4", "93.184.216.22", "M4 fwd fail mixed", mustAddr("93.184.216.22"), check(ctx, lookup, mustAddr("93.184.216.22"))),
		sceneFromCheck("aaaa-only-ipv4", "ipv4", "93.184.216.23", "M4 AAAA only", mustAddr("93.184.216.23"), check(ctx, lookup, mustAddr("93.184.216.23"))),
		sceneFromCheck("root-ptr-with-confirm", "ipv4", "93.184.216.24", "M4 root + ok", mustAddr("93.184.216.24"), check(ctx, lookup, mustAddr("93.184.216.24"))),
		sceneFromCheck("a-only-ipv6", "ipv6", "2606:4700::21", "M4 A only v6", mustAddr("2606:4700::21"), check(ctx, lookup, mustAddr("2606:4700::21"))),
		{
			File: "legacy-forward-missing-outcome",
			IP:   ipSpec{Kind: "ipv4", Address: "93.184.216.25", Label: "M4 legacy forward"},
			Row: row(mustAddr("93.184.216.25"), dnsbl.FCrDNSResult{
				Status: dnsbl.FCrDNSMismatch,
				Names:  []string{"legacy-ptr.example.com."},
				Forwards: []dnsbl.FCrDNSForwardLookup{{
					Name: "legacy-ptr.example.com.",
				}},
			}),
		},
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(scenes); err != nil {
		panic(err)
	}
}
