package dnshealth

import (
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

type recordDNSStub struct {
	mu              sync.Mutex
	replies         map[string]dnsReply
	delay           time.Duration
	truncateUDPKeys map[string]bool
	truncateTCPKeys map[string]bool
}

type dnsReply struct {
	rcode   int
	answers []dns.RR
	noReply bool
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

func (s *recordDNSStub) setTruncateUDP(qname string, qtype uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncateUDPKeys == nil {
		s.truncateUDPKeys = map[string]bool{}
	}
	s.truncateUDPKeys[s.key(qname, qtype)] = true
}

func (s *recordDNSStub) setTruncateTCP(qname string, qtype uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.truncateTCPKeys == nil {
		s.truncateTCPKeys = map[string]bool{}
	}
	s.truncateTCPKeys[s.key(qname, qtype)] = true
}

func (s *recordDNSStub) serveDNS(w dns.ResponseWriter, req *dns.Msg) {
	s.mu.Lock()
	key := s.key(req.Question[0].Name, req.Question[0].Qtype)
	reply, ok := s.replies[key]
	truncateUDP := s.truncateUDPKeys != nil && s.truncateUDPKeys[key]
	truncateTCP := s.truncateTCPKeys != nil && s.truncateTCPKeys[key]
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
	if !ok || reply.noReply {
		return
	}
	m.Rcode = reply.rcode
	m.Answer = reply.answers
	netName := w.RemoteAddr().Network()
	if truncateUDP && netName == "udp" {
		m.Truncated = true
		m.Truncate(512)
	}
	if truncateTCP && netName == "tcp" {
		m.Truncated = true
	}
	_ = w.WriteMsg(m)
}

func startRecordDNSStub(t *testing.T, stub *recordDNSStub) string {
	t.Helper()
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0}
	var (
		udpConn     *net.UDPConn
		tcpListener *net.TCPListener
		err         error
	)
	for attempt := 0; attempt < 8; attempt++ {
		udpConn, err = net.ListenUDP("udp", addr)
		if err != nil {
			t.Fatal(err)
		}
		port := udpConn.LocalAddr().(*net.UDPAddr).Port
		tcpListener, err = net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err == nil {
			break
		}
		_ = udpConn.Close()
		udpConn = nil
		if attempt == 7 {
			t.Fatal(err)
		}
	}
	port := udpConn.LocalAddr().(*net.UDPAddr).Port
	_ = port
	handler := dns.HandlerFunc(stub.serveDNS)
	udpSrv := &dns.Server{PacketConn: udpConn, Handler: handler}
	tcpSrv := &dns.Server{Listener: tcpListener, Handler: handler}
	go func() { _ = udpSrv.ActivateAndServe() }()
	go func() { _ = tcpSrv.ActivateAndServe() }()
	t.Cleanup(func() {
		_ = udpSrv.Shutdown()
		_ = tcpSrv.Shutdown()
	})
	return tcpListener.Addr().String()
}
