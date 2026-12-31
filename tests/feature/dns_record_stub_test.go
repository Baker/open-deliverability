package feature_test

import (
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
	"go.laravel.com/laraveltest"

	"app/dnsbl"
	"app/services"
)

type recordDNSStub struct {
	mu      sync.Mutex
	replies map[string]dnsReply
	delay   time.Duration
}

type dnsReply struct {
	rcode   int
	answers []dns.RR
	delay   time.Duration
}

func (s *recordDNSStub) key(qname string, qtype uint16) string {
	return strings.ToLower(qname) + "/" + dns.TypeToString[qtype]
}

func (s *recordDNSStub) set(qname string, qtype uint16, reply dnsReply) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.replies == nil {
		s.replies = map[string]dnsReply{}
	}
	s.replies[s.key(qname, qtype)] = reply
}

func (s *recordDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	s.mu.Lock()
	reply, ok := s.replies[s.key(req.Question[0].Name, req.Question[0].Qtype)]
	s.mu.Unlock()

	sleep := s.delay
	if ok && reply.delay > 0 {
		sleep = reply.delay
	}
	if sleep > 0 {
		time.Sleep(sleep)
	}

	m := new(dns.Msg)
	m.SetReply(req)
	if !ok {
		m.Rcode = dns.RcodeNameError
		_ = w.WriteMsg(m)
		return
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
	_ = w.WriteMsg(m)
}

func startRecordDNSStub(t *testing.T, stub *recordDNSStub) string {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	srv := &dns.Server{PacketConn: conn, Handler: dns.HandlerFunc(stub.serveDNS)}
	go func() { _ = srv.ActivateAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown() })
	return conn.LocalAddr().String()
}

func useRecordNetDNS(t *testing.T, client *laraveltest.Client, stub *recordDNSStub) {
	t.Helper()
	t.Setenv("DNSBL_NAMESERVER", startRecordDNSStub(t, stub))
	services.From(client.Context()).DNSRecords = dnsbl.RecordNet{}
}
