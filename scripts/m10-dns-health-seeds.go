//go:build ignore

// Emit JSON scenes for M10 PR screenshots using real dnshealth.Check against a local DNS stub.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"

	"app/dnsbl"
	"app/dnshealth"
	"app/models"
)

type domainSpec struct {
	Domain string `json:"domain"`
	Label  string `json:"label"`
}

type scene struct {
	File       string          `json:"file"`
	Domain     domainSpec      `json:"domain"`
	CheckedAt  string          `json:"checked_at,omitempty"`
	Checks     json.RawMessage `json:"checks,omitempty"`
	SkipInsert bool            `json:"skip_insert,omitempty"`
}

type seedDNSStub struct {
	mu      sync.Mutex
	replies map[string]dnsReply
	delay   map[string]time.Duration
}

type dnsReply struct {
	rcode   int
	answers []dns.RR
	delay   time.Duration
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

func (s *seedDNSStub) setDelay(qname string, qtype uint16, d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.delay == nil {
		s.delay = map[string]time.Duration{}
	}
	s.delay[s.key(qname, qtype)] = d
}

func (s *seedDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	s.mu.Lock()
	key := s.key(req.Question[0].Name, req.Question[0].Qtype)
	reply, ok := s.replies[key]
	sleep := s.delay[key]
	s.mu.Unlock()
	if sleep > 0 {
		time.Sleep(sleep)
	}
	m := new(dns.Msg)
	m.SetReply(req)
	if !ok {
		m.Rcode = dns.RcodeSuccess
		_ = w.WriteMsg(m)
		return
	}
	if reply.delay > 0 {
		time.Sleep(reply.delay)
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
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
	go func() { _ = (&dns.Server{PacketConn: udpConn, Handler: handler}).ActivateAndServe() }()
	go func() { _ = (&dns.Server{Listener: tcpListener, Handler: handler}).ActivateAndServe() }()
	return net.JoinHostPort("127.0.0.1", fmt.Sprint(port))
}

func zone(domain string) string {
	if strings.HasSuffix(domain, ".") {
		return domain
	}
	return domain + "."
}

func txt(domain, record string) dnsReply {
	z := zone(domain)
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.TXT{
			Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 60},
			Txt: []string{record},
		}},
	}
}

func mxHost(zoneName, host string, pref uint16) dnsReply {
	z := zone(zoneName)
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: z, Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: 60},
			Preference: pref, Mx: host + ".",
		}},
	}
}

func stubHealthyMXSPF(stub *seedDNSStub, domain string) {
	domain = strings.TrimSuffix(domain, ".")
	host := "mx." + domain
	stub.set(zone(domain), dns.TypeMX, mxHost(domain, host, 10))
	stub.set(zone(domain), dns.TypeTXT, txt(domain, "v=spf1 -all"))
}

func dmarcZone(domain string) string {
	return zone("_dmarc." + strings.TrimSuffix(domain, "."))
}

func stubDMARC(stub *seedDNSStub, domain, record string) {
	stub.set(dmarcZone(domain), dns.TypeTXT, txt("_dmarc."+strings.TrimSuffix(domain, "."), record))
}

func checkWithStub(stub *seedDNSStub, domain string) models.DNSHealthChecks {
	os.Setenv("DNSBL_NAMESERVER", startSeedDNS(stub))
	return dnshealth.Check(context.Background(), dnsbl.RecordNet{}, domain)
}

func marshalChecks(c models.DNSHealthChecks) json.RawMessage {
	b, err := json.Marshal(c)
	if err != nil {
		panic(err)
	}
	return b
}

func sceneFromChecks(file, domain, label string, checkedAt time.Time, c models.DNSHealthChecks) scene {
	s := scene{File: file, Domain: domainSpec{Domain: domain, Label: label}}
	if !checkedAt.IsZero() {
		s.CheckedAt = checkedAt.UTC().Format(time.RFC3339)
	}
	if c.MX.Status != "" || c.SPF.Status != "" || c.DMARC.Status != "" {
		s.Checks = marshalChecks(c)
	}
	return s
}

func main() {
	freshAt := time.Now().UTC().Add(-3 * time.Minute)
	staleAt := time.Now().UTC().Add(-6 * time.Hour)
	var scenes []scene

	// Before M10: MX + SPF from parent stack, no dmarc key (avoid Go zero-value dmarc in JSON).
	beforeChecks := json.RawMessage(
		`{"mx":{"status":"ok","records":[{"host":"mx.legacy.example.com","priority":10}]},"spf":{"status":"ok","record":"v=spf1 -all"}}`,
	)
	scenes = append(scenes, scene{
		File:      "before-parent",
		Domain:    domainSpec{Domain: "legacy.example.com"},
		CheckedAt: freshAt.Format(time.RFC3339),
		Checks:    beforeChecks,
	})

	add := func(file, domain string, setup func(*seedDNSStub), at time.Time) {
		stub := &seedDNSStub{}
		setup(stub)
		c := checkWithStub(stub, domain)
		scenes = append(scenes, sceneFromChecks(file, domain, "", at, c))
	}

	add("dmarc-ok-reject", "dmarc-reject.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-reject.example.com")
		stubDMARC(stub, "dmarc-reject.example.com", "v=DMARC1; p=reject; rua=mailto:reports@dmarc-reject.example.com; aspf=r; adkim=r")
	}, freshAt)

	add("dmarc-ok-quarantine", "dmarc-quarantine.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-quarantine.example.com")
		stubDMARC(stub, "dmarc-quarantine.example.com", "v=DMARC1; p=quarantine; rua=mailto:reports@dmarc-quarantine.example.com")
	}, freshAt)

	add("dmarc-ok-warn", "dmarc-warn.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-warn.example.com")
		stubDMARC(stub, "dmarc-warn.example.com", "v=DMARC1; p=reject; sp=none; pct=50; rua=mailto:reports@dmarc-warn.example.com")
	}, freshAt)

	add("dmarc-none", "dmarc-none.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-none.example.com")
		stubDMARC(stub, "dmarc-none.example.com", "v=DMARC1; p=none; rua=mailto:reports@dmarc-none.example.com")
	}, freshAt)

	add("dmarc-missing", "missing-dmarc.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "missing-dmarc.example.com")
		stub.set(dmarcZone("missing-dmarc.example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
		stub.set(dmarcZone("example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
	}, freshAt)

	add("dmarc-multiple", "dmarc-multi.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-multi.example.com")
		z := dmarcZone("dmarc-multi.example.com")
		stub.set(z, dns.TypeTXT, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{
				&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=none"}},
				&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=reject"}},
			},
		})
	}, freshAt)

	add("dmarc-txt-order", "dmarc-order.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-order.example.com")
		z := dmarcZone("dmarc-order.example.com")
		stub.set(z, dns.TypeTXT, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{
				&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=DMARC1; p=reject; rua=mailto:reports@dmarc-order.example.com"}},
				&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"p=none; v=DMARC1"}},
			},
		})
	}, freshAt)

	add("dmarc-invalid", "dmarc-invalid.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-invalid.example.com")
		stubDMARC(stub, "dmarc-invalid.example.com", "v=DMARC1; pct=broken; p=none")
	}, freshAt)

	{
		goodStub := &seedDNSStub{}
		stubHealthyMXSPF(goodStub, "dmarc-error.example.com")
		stubDMARC(goodStub, "dmarc-error.example.com", "v=DMARC1; p=quarantine; rua=mailto:reports@dmarc-error.example.com")
		prev := checkWithStub(goodStub, "dmarc-error.example.com")
		prevAt := freshAt.Add(-2 * time.Hour)

		badStub := &seedDNSStub{}
		stubHealthyMXSPF(badStub, "dmarc-error.example.com")
		badStub.setDelay(dmarcZone("dmarc-error.example.com"), dns.TypeTXT, 10*time.Second)
		stubDMARC(badStub, "dmarc-error.example.com", "v=DMARC1; p=quarantine")
		next := checkWithStub(badStub, "dmarc-error.example.com")
		merged := models.MergeDNSHealthChecks(prev, prevAt, next)
		scenes = append(scenes, sceneFromChecks("dmarc-error-last-good", "dmarc-error.example.com", "", freshAt, merged))
	}

	add("dmarc-org-fallback", "mail.sub.dmarc.test", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "mail.sub.dmarc.test")
		stub.set(dmarcZone("mail.sub.dmarc.test"), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
		stubDMARC(stub, "dmarc.test", "v=DMARC1; p=reject; rua=mailto:reports@dmarc.test")
	}, freshAt)

	add("dmarc-org-fallback-sp-none", "a.b.example.co.uk", func(stub *seedDNSStub) {
		sub := "a.b.example.co.uk"
		stubHealthyMXSPF(stub, sub)
		stub.set(dmarcZone(sub), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
		stubDMARC(stub, "example.co.uk", "v=DMARC1; p=reject; sp=none; rua=mailto:d@example.co.uk")
	}, freshAt)

	add("dmarc-stale", "dmarc-stale.example.com", func(stub *seedDNSStub) {
		stubHealthyMXSPF(stub, "dmarc-stale.example.com")
		stubDMARC(stub, "dmarc-stale.example.com", "v=DMARC1; p=reject; rua=mailto:reports@dmarc-stale.example.com")
	}, staleAt)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(scenes)
}
