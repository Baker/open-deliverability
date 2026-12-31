//go:build ignore

// Emit JSON scenes for M5b PR screenshots using real dnshealth.Check against a local DNS stub.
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

func mxNull(zoneName string, pref uint16) dnsReply {
	z := zone(zoneName)
	return dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.MX{
			Hdr:        dns.RR_Header{Name: z, Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: 60},
			Preference: pref, Mx: ".",
		}},
	}
}

func stubHealthyMX(stub *seedDNSStub, domain string) {
	host := "mx." + strings.TrimSuffix(domain, ".")
	stub.set(zone(domain), dns.TypeMX, mxHost(domain, host, 10))
}

func stubHealthyDMARC(stub *seedDNSStub, apex string) {
	apex = strings.TrimSuffix(apex, ".")
	host := "_dmarc." + apex
	stub.set(zone(host), dns.TypeTXT, txt(host, "v=DMARC1; p=reject; rua=mailto:reports@"+apex))
}

func seedSPFScene(stub *seedDNSStub, domain string) {
	stubHealthyMX(stub, domain)
	stubHealthyDMARC(stub, domain)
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
	if c.MX.Status != "" || c.SPF.Status != "" {
		s.Checks = marshalChecks(c)
	}
	return s
}

func stubSPFChain(stub *seedDNSStub, apex string, depth int) {
	if depth == 0 {
		stub.set(zone(apex), dns.TypeTXT, txt(apex, "v=spf1 -all"))
		return
	}
	child := fmt.Sprintf("n%d.%s", depth, apex)
	stub.set(zone(apex), dns.TypeTXT, txt(apex, "v=spf1 include:"+child+" -all"))
	stubSPFChain(stub, child, depth-1)
}

func stubSPFMXHeavy(stub *seedDNSStub, apex string) {
	var parts []string
	for i := 0; i < 5; i++ {
		host := fmt.Sprintf("i%d.%s", i, apex)
		parts = append(parts, "include:"+host)
		stub.set(zone(host), dns.TypeTXT, txt(host, "v=spf1 -all"))
	}
	var mxRR []dns.RR
	for i := 0; i < 6; i++ {
		host := fmt.Sprintf("mx%d.%s", i, apex)
		hostZone := zone(host)
		mxRR = append(mxRR, &dns.MX{
			Hdr:        dns.RR_Header{Name: zone(apex), Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: uint16(10 + i),
			Mx:         hostZone,
		})
		stub.set(hostZone, dns.TypeA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.A{
				Hdr: dns.RR_Header{Name: hostZone, Rrtype: dns.TypeA, Class: dns.ClassINET},
				A:   net.IPv4(203, 0, 113, byte(i+1)).To4(),
			}},
		})
		stub.set(hostZone, dns.TypeAAAA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.AAAA{
				Hdr:  dns.RR_Header{Name: hostZone, Rrtype: dns.TypeAAAA, Class: dns.ClassINET},
				AAAA: net.ParseIP("2001:db8::1"),
			}},
		})
	}
	stub.set(zone(apex), dns.TypeTXT, txt(apex, "v=spf1 mx "+strings.Join(parts, " ")+" -all"))
	stub.set(zone(apex), dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, answers: mxRR})
	stub.set(zone(apex), dns.TypeAAAA, dnsReply{rcode: dns.RcodeSuccess})
}

func stubMXManyHosts(stub *seedDNSStub, apex string, count int) {
	var mxRR []dns.RR
	for i := 0; i < count; i++ {
		host := fmt.Sprintf("h%d.%s", i, apex)
		hostZone := zone(host)
		mxRR = append(mxRR, &dns.MX{
			Hdr:        dns.RR_Header{Name: zone(apex), Rrtype: dns.TypeMX, Class: dns.ClassINET},
			Preference: uint16(10 + i),
			Mx:         hostZone,
		})
		stub.set(hostZone, dns.TypeA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.A{
				Hdr: dns.RR_Header{Name: hostZone, Rrtype: dns.TypeA, Class: dns.ClassINET},
				A:   net.IPv4(203, 0, 113, byte((i%200)+1)).To4(),
			}},
		})
	}
	stub.set(zone(apex), dns.TypeMX, dnsReply{rcode: dns.RcodeSuccess, answers: mxRR})
}

func main() {
	freshAt := time.Now().UTC().Add(-3 * time.Minute)
	staleAt := time.Now().UTC().Add(-6 * time.Hour)
	var scenes []scene

	scenes = append(scenes, scene{File: "never-checked", Domain: domainSpec{Domain: "never-checked.example.com"}, SkipInsert: true})

	// SPF ok + nested include (same domain)
	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-ok.example.com"), dns.TypeTXT, txt("spf-ok.example.com", "v=spf1 include:send.spf-ok.example.com ~all"))
		stub.set(zone("send.spf-ok.example.com"), dns.TypeTXT, txt("send.spf-ok.example.com", "v=spf1 -all"))
		stub.set(zone("spf-ok.example.com"), dns.TypeMX, mxHost("spf-ok.example.com", "mx.spf-ok.example.com", 10))
		stubHealthyDMARC(stub, "spf-ok.example.com")
		c := checkWithStub(stub, "spf-ok.example.com")
		scenes = append(scenes, sceneFromChecks("spf-ok", "spf-ok.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-nested.example.com"), dns.TypeTXT, txt("spf-nested.example.com", "v=spf1 include:inner.spf-nested.example.com -all"))
		stub.set(zone("inner.spf-nested.example.com"), dns.TypeTXT, txt("inner.spf-nested.example.com", "v=spf1 -all"))
		seedSPFScene(stub, "spf-nested.example.com")
		c := checkWithStub(stub, "spf-nested.example.com")
		scenes = append(scenes, sceneFromChecks("spf-nested-include", "spf-nested.example.com", "", freshAt, c))
	}

	for _, spec := range []struct {
		file   string
		domain string
		setup  func(*seedDNSStub)
	}{
		{
			file:   "spf-missing",
			domain: "spf-missing.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-missing.example.com"), dns.TypeTXT, dnsReply{rcode: dns.RcodeSuccess})
			},
		},
		{
			file:   "spf-multiple",
			domain: "spf-multi.example.com",
			setup: func(stub *seedDNSStub) {
				z := zone("spf-multi.example.com")
				stub.set(z, dns.TypeTXT, dnsReply{
					rcode: dns.RcodeSuccess,
					answers: []dns.RR{
						&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 -all"}},
						&dns.TXT{Hdr: dns.RR_Header{Name: z, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"v=spf1 include:other.example -all"}},
					},
				})
			},
		},
		{
			file:   "spf-syntax-error",
			domain: "spf-syntax.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-syntax.example.com"), dns.TypeTXT, txt("spf-syntax.example.com", "v=spf1 notreal -all"))
			},
		},
		{
			file:   "spf-too-many-lookups",
			domain: "spf-eleven.example.com",
			setup: func(stub *seedDNSStub) {
				stubSPFChain(stub, "spf-eleven.example.com", 11)
			},
		},
		{
			file:   "spf-void-lookups",
			domain: "spf-void.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-void.example.com"), dns.TypeTXT, txt("spf-void.example.com", "v=spf1 exists:gone1.example exists:gone2.example exists:gone3.example -all"))
				for _, d := range []string{"gone1.example", "gone2.example", "gone3.example"} {
					stub.set(zone(d), dns.TypeTXT, dnsReply{rcode: dns.RcodeNameError})
				}
			},
		},
		{
			file:   "spf-include-no-spf",
			domain: "spf-noinc.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-noinc.example.com"), dns.TypeTXT, txt("spf-noinc.example.com", "v=spf1 include:nosp.example -all"))
				stub.set(zone("nosp.example"), dns.TypeTXT, dnsReply{
					rcode: dns.RcodeSuccess,
					answers: []dns.RR{&dns.TXT{
						Hdr: dns.RR_Header{Name: zone("nosp.example"), Rrtype: dns.TypeTXT, Class: dns.ClassINET},
						Txt: []string{"not an spf record"},
					}},
				})
			},
		},
		{
			file:   "spf-include-loop",
			domain: "spf-loop.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-loop.example.com"), dns.TypeTXT, txt("spf-loop.example.com", "v=spf1 include:child.spf-loop.example.com -all"))
				stub.set(zone("child.spf-loop.example.com"), dns.TypeTXT, txt("child.spf-loop.example.com", "v=spf1 include:spf-loop.example.com -all"))
			},
		},
		{
			file:   "spf-redirect-loop",
			domain: "spf-redir-loop.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-redir-loop.example.com"), dns.TypeTXT, txt("spf-redir-loop.example.com", "v=spf1 redirect=peer.spf-redir-loop.example.com"))
				stub.set(zone("peer.spf-redir-loop.example.com"), dns.TypeTXT, txt("peer.spf-redir-loop.example.com", "v=spf1 redirect=spf-redir-loop.example.com"))
			},
		},
		{
			file:   "spf-macro",
			domain: "spf-macro.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-macro.example.com"), dns.TypeTXT, txt("spf-macro.example.com", "v=spf1 include:%{d}._spf.example.com exists:%{i}._check.example -all"))
			},
		},
		{
			file:   "spf-plus-all",
			domain: "spf-plus.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-plus.example.com"), dns.TypeTXT, txt("spf-plus.example.com", "v=spf1 +all"))
			},
		},
		{
			file:   "spf-question-all",
			domain: "spf-question.example.com",
			setup: func(stub *seedDNSStub) {
				stub.set(zone("spf-question.example.com"), dns.TypeTXT, txt("spf-question.example.com", "v=spf1 ?all"))
			},
		},
	} {
		stub := &seedDNSStub{}
		spec.setup(stub)
		seedSPFScene(stub, spec.domain)
		c := checkWithStub(stub, spec.domain)
		scenes = append(scenes, sceneFromChecks(spec.file, spec.domain, "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-redirect.example.com"), dns.TypeTXT, txt("spf-redirect.example.com", "v=spf1 redirect=targets.spf-redirect.example.com"))
		stub.set(zone("targets.spf-redirect.example.com"), dns.TypeTXT, txt("targets.spf-redirect.example.com", "v=spf1 -all"))
		seedSPFScene(stub, "spf-redirect.example.com")
		c := checkWithStub(stub, "spf-redirect.example.com")
		scenes = append(scenes, sceneFromChecks("spf-redirect", "spf-redirect.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-redirall.example.com"), dns.TypeTXT, txt("spf-redirall.example.com", "v=spf1 -all redirect=ignored.spf-redirall.example.com"))
		stub.set(zone("ignored.spf-redirall.example.com"), dns.TypeTXT, txt("ignored.spf-redirall.example.com", "v=spf1 +all"))
		seedSPFScene(stub, "spf-redirall.example.com")
		c := checkWithStub(stub, "spf-redirall.example.com")
		scenes = append(scenes, sceneFromChecks("spf-all-redirect-ignored", "spf-redirall.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stubSPFMXHeavy(stub, "spf-mx-heavy.example.com")
		stubHealthyDMARC(stub, "spf-mx-heavy.example.com")
		c := checkWithStub(stub, "spf-mx-heavy.example.com")
		scenes = append(scenes, sceneFromChecks("spf-mx-heavy", "spf-mx-heavy.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-deep.example.com"), dns.TypeTXT, txt("spf-deep.example.com", "v=spf1 include:l1.spf-deep.example.com -all"))
		stub.set(zone("l1.spf-deep.example.com"), dns.TypeTXT, txt("l1.spf-deep.example.com", "v=spf1 include:l2.spf-deep.example.com -all"))
		stub.set(zone("l2.spf-deep.example.com"), dns.TypeTXT, txt("l2.spf-deep.example.com", "v=spf1 include:l3.spf-deep.example.com -all"))
		stub.set(zone("l3.spf-deep.example.com"), dns.TypeTXT, txt("l3.spf-deep.example.com", "v=spf1 -all"))
		seedSPFScene(stub, "spf-deep.example.com")
		c := checkWithStub(stub, "spf-deep.example.com")
		scenes = append(scenes, sceneFromChecks("spf-deep-nesting", "spf-deep.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-redir-plusall.example.com"), dns.TypeTXT, txt("spf-redir-plusall.example.com", "v=spf1 redirect=plus.spf-redir-plusall.example.com"))
		stub.set(zone("plus.spf-redir-plusall.example.com"), dns.TypeTXT, txt("plus.spf-redir-plusall.example.com", "v=spf1 +all"))
		seedSPFScene(stub, "spf-redir-plusall.example.com")
		c := checkWithStub(stub, "spf-redir-plusall.example.com")
		scenes = append(scenes, sceneFromChecks("spf-redirect-plusall-warning", "spf-redir-plusall.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		stubMXManyHosts(stub, "spf-mx-many.example.com", 12)
		stub.set(zone("spf-mx-many.example.com"), dns.TypeTXT, txt("spf-mx-many.example.com", "v=spf1 mx -all"))
		stubHealthyDMARC(stub, "spf-mx-many.example.com")
		c := checkWithStub(stub, "spf-mx-many.example.com")
		scenes = append(scenes, sceneFromChecks("spf-too-many-mx-names", "spf-mx-many.example.com", "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		apex := "spf-branch.example.com"
		stub.set(zone(apex), dns.TypeTXT, txt(apex, "v=spf1 include:a.spf-branch.example.com include:b.spf-branch.example.com -all"))
		stub.set(zone("a.spf-branch.example.com"), dns.TypeTXT, txt("a.spf-branch.example.com", "v=spf1 -all"))
		stub.set(zone("b.spf-branch.example.com"), dns.TypeTXT, txt("b.spf-branch.example.com", "v=spf1 -all"))
		seedSPFScene(stub, apex)
		c := checkWithStub(stub, apex)
		scenes = append(scenes, sceneFromChecks("spf-branching-includes", apex, "", freshAt, c))
	}

	{
		stub := &seedDNSStub{}
		apex := "spf-avoid.example.com"
		stub.set(zone(apex), dns.TypeTXT, txt(apex, "v=spf1 a:miss.spf-avoid.example.com -all"))
		stub.set(zone("miss.spf-avoid.example.com"), dns.TypeA, dnsReply{rcode: dns.RcodeNameError})
		stub.set(zone("miss.spf-avoid.example.com"), dns.TypeAAAA, dnsReply{rcode: dns.RcodeNameError})
		seedSPFScene(stub, apex)
		c := checkWithStub(stub, apex)
		scenes = append(scenes, sceneFromChecks("spf-a-void-hop", apex, "", freshAt, c))
	}

	// SPF error with last good
	{
		goodStub := &seedDNSStub{}
		goodStub.set(zone("spf-timeout.example.com"), dns.TypeTXT, txt("spf-timeout.example.com", "v=spf1 include:stable.example -all"))
		goodStub.set(zone("stable.example"), dns.TypeTXT, txt("stable.example", "v=spf1 -all"))
		seedSPFScene(goodStub, "spf-timeout.example.com")
		prev := checkWithStub(goodStub, "spf-timeout.example.com")
		prevAt := staleAt.Add(-2 * time.Hour)

		badStub := &seedDNSStub{}
		badStub.setDelay(zone("spf-timeout.example.com"), dns.TypeTXT, 10*time.Second)
		badStub.set(zone("spf-timeout.example.com"), dns.TypeTXT, txt("spf-timeout.example.com", "v=spf1 include:stable.example -all"))
		next := checkWithStub(badStub, "spf-timeout.example.com")
		merged := models.MergeDNSHealthChecks(prev, prevAt, next)
		merged.MX = models.DNSHealthMX{
			Status:  models.MXStatusOK,
			Records: []models.DNSHealthMXHost{{Host: "mx.spf-timeout.example.com", Priority: 10}},
		}
		scenes = append(scenes, sceneFromChecks("spf-error-last-good", "spf-timeout.example.com", "", freshAt, merged))
	}

	// Stale (old checked_at, still valid checks)
	{
		stub := &seedDNSStub{}
		stub.set(zone("spf-stale.example.com"), dns.TypeTXT, txt("spf-stale.example.com", "v=spf1 ~all"))
		seedSPFScene(stub, "spf-stale.example.com")
		c := checkWithStub(stub, "spf-stale.example.com")
		scenes = append(scenes, sceneFromChecks("spf-stale", "spf-stale.example.com", "", staleAt, c))
	}

	// MX invalid copy states
	{
		stub := &seedDNSStub{}
		stub.set(zone("mx-mixed-null.example.com"), dns.TypeMX, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{
				&dns.MX{Hdr: dns.RR_Header{Name: zone("mx-mixed-null.example.com"), Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 0, Mx: "."},
				&dns.MX{Hdr: dns.RR_Header{Name: zone("mx-mixed-null.example.com"), Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 10, Mx: "mx.example."},
			},
		})
		stub.set(zone("mx-mixed-null.example.com"), dns.TypeTXT, txt("mx-mixed-null.example.com", "v=spf1 -all"))
		stubHealthyDMARC(stub, "mx-mixed-null.example.com")
		c := checkWithStub(stub, "mx-mixed-null.example.com")
		scenes = append(scenes, sceneFromChecks("mx-invalid-mixed-null", "mx-mixed-null.example.com", "MX mixed null", freshAt, c))
	}
	{
		stub := &seedDNSStub{}
		stub.set(zone("mx-bad-null.example.com"), dns.TypeMX, mxNull("mx-bad-null.example.com", 5))
		stub.set(zone("mx-bad-null.example.com"), dns.TypeTXT, txt("mx-bad-null.example.com", "v=spf1 -all"))
		stubHealthyDMARC(stub, "mx-bad-null.example.com")
		c := checkWithStub(stub, "mx-bad-null.example.com")
		scenes = append(scenes, sceneFromChecks("mx-invalid-null-priority", "mx-bad-null.example.com", "MX bad null", freshAt, c))
	}

	// Before parent: MX-focused row without evaluated SPF (legacy empty)
	beforeChecks, _ := json.Marshal(models.DNSHealthChecks{
		MX: models.DNSHealthMX{
			Status:  models.MXStatusOK,
			Records: []models.DNSHealthMXHost{{Host: "mx.before.example.com", Priority: 10}},
		},
	})
	scenes = append(scenes, scene{
		File:      "before-parent",
		Domain:    domainSpec{Domain: "before-parent.example.com", Label: "Legacy MX-only (SPF unchecked)"},
		CheckedAt: freshAt.Format(time.RFC3339),
		Checks:    beforeChecks,
	})

	// Unrecognized statuses (stored shape only for UI)
	weird, _ := json.Marshal(models.DNSHealthChecks{
		MX:  models.DNSHealthMX{Status: "mystery_mx"},
		SPF: models.DNSHealthSPF{Status: "mystery_spf"},
	})
	scenes = append(scenes, scene{
		File:      "dns-unrecognized-status",
		Domain:    domainSpec{Domain: "dns-weird.example.com", Label: "Unrecognized"},
		CheckedAt: freshAt.Format(time.RFC3339),
		Checks:    weird,
	})

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(scenes)
}
