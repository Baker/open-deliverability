package feature_test

import (
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/dnsbl"
	"app/jobs"
	"app/models"
	"app/tests"
)

func ptrZone(ip string) string {
	name, err := dns.ReverseAddr(ip)
	if err != nil {
		panic(err)
	}
	return dns.CanonicalName(name)
}

func TestIPReverseDNSForwardConfirmedIPv4(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.10", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	ptrHost := "mail.example.com."
	stub.set(ptrZone("93.184.216.10"), dns.TypePTR, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{Name: ptrZone("93.184.216.10"), Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: ptrHost,
		}},
	})
	stub.set(dns.Fqdn(ptrHost), dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: dns.Fqdn(ptrHost), Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(93, 184, 216, 10).To4(),
		}},
	})

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.AssertDatabaseHas("ip_reverse_dns", db.Values{"monitored_ip_id": ip.ID})
	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.AssertDatabaseCount("ip_reverse_dns", 1)

	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().AssertInertia("Monitors/Show").
		AssertProp("reverse_dns.label", "Reverse DNS confirmed").
		AssertProp("reverse_dns.detail", "This IP's PTR name resolves back to it (forward-confirmed reverse DNS). Use mail.example.com in your server's HELO/EHLO.").
		AssertProp("reverse_dns.status", "forward_confirmed")
}

func TestIPReverseDNSForwardConfirmedIPv6(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	addr := "2606:4700::10"
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv6", Address: addr, LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	ptrHost := "v6.example.com."
	stub.set(ptrZone(addr), dns.TypePTR, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{Name: ptrZone(addr), Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: ptrHost,
		}},
	})
	stub.set(dns.Fqdn(ptrHost), dns.TypeAAAA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.AAAA{
			Hdr:  dns.RR_Header{Name: dns.Fqdn(ptrHost), Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
			AAAA: net.ParseIP(addr),
		}},
	})

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("reverse_dns.status", "forward_confirmed")
}

func TestIPReverseDNSMissingIPv4AndIPv6(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	for _, spec := range []struct {
		addr string
		kind string
	}{
		{"93.184.216.11", "ipv4"},
		{"2606:4700::11", "ipv6"},
	} {
		ip := models.MonitoredIP{TeamID: team.ID, Kind: spec.kind, Address: spec.addr, LastStatus: "unknown"}
		if err := model.Create(client.Context(), &ip); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{}
		useRecordNetDNS(t, client, stub)
		stub.set(ptrZone(spec.addr), dns.TypePTR, dnsReply{rcode: dns.RcodeNameError})

		client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
			AssertProp("reverse_dns.label", "No reverse DNS (PTR) record").
			AssertProp("reverse_dns.status", "missing")
	}
}

func TestIPMonitorShowUnmapsIPv4MappedAddress(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv6", Address: "::ffff:93.184.216.20", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("monitor.address", "93.184.216.20")
}

func TestIPReverseDNSMismatchShowsPtrLines(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.13", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	got := models.IPReverseDNSResultFrom(netip.MustParseAddr(ip.Address), dnsbl.FCrDNSResult{
		Status: dnsbl.FCrDNSMismatch,
		Names:  []string{"mail.example.com"},
		Forwards: []dnsbl.FCrDNSForwardLookup{{
			Name: "mail.example.com", Addrs: []netip.Addr{netip.MustParseAddr("93.184.216.99")},
		}},
	})
	row := models.IPReverseDNS{MonitoredIPID: ip.ID, Result: db.NewJSON(got)}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	view := models.ReverseDNSViewFrom(&row)
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("reverse_dns.ptr_lines", view.PtrLines)
}

func TestIPReverseDNSMismatchIPv4AndIPv6(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	for _, spec := range []struct {
		addr    string
		kind    string
		ptrHost string
		other   string
	}{
		{"93.184.216.10", "ipv4", "mail.example.com.", "93.184.216.99"},
		{"2606:4700::12", "ipv6", "v6-mismatch.example.com.", "2606:4700::99"},
	} {
		ip := models.MonitoredIP{TeamID: team.ID, Kind: spec.kind, Address: spec.addr, LastStatus: "unknown"}
		if err := model.Create(client.Context(), &ip); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{}
		useRecordNetDNS(t, client, stub)
		stub.set(ptrZone(spec.addr), dns.TypePTR, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.PTR{
				Hdr: dns.RR_Header{Name: ptrZone(spec.addr), Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
				Ptr: spec.ptrHost,
			}},
		})
		if spec.kind == "ipv4" {
			stub.set(dns.Fqdn(spec.ptrHost), dns.TypeA, dnsReply{
				rcode: dns.RcodeSuccess,
				answers: []dns.RR{&dns.A{
					Hdr: dns.RR_Header{Name: dns.Fqdn(spec.ptrHost), Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
					A:   net.ParseIP(spec.other).To4(),
				}},
			})
		} else {
			stub.set(dns.Fqdn(spec.ptrHost), dns.TypeAAAA, dnsReply{
				rcode: dns.RcodeSuccess,
				answers: []dns.RR{&dns.AAAA{
					Hdr:  dns.RR_Header{Name: dns.Fqdn(spec.ptrHost), Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: 60},
					AAAA: net.ParseIP(spec.other),
				}},
			})
		}

		client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
		row, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		view := models.ReverseDNSViewFrom(&row)
		if len(view.PtrLines) != 1 || !strings.Contains(view.PtrLines[0].Detail, spec.other) {
			t.Fatalf("ptr_lines = %#v", view.PtrLines)
		}
		client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
			AssertProp("reverse_dns.label", "Reverse DNS does not match this IP").
			AssertProp("reverse_dns.status", "mismatch")
	}
}

func TestIPReverseDNSErrorIPv4AndIPv6(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	for _, addr := range []string{"93.184.216.12", "2606:4700::13"} {
		kind := "ipv4"
		if strings.Contains(addr, ":") {
			kind = "ipv6"
		}
		ip := models.MonitoredIP{TeamID: team.ID, Kind: kind, Address: addr, LastStatus: "unknown"}
		if err := model.Create(client.Context(), &ip); err != nil {
			t.Fatal(err)
		}
		stub := &recordDNSStub{delay: 5 * time.Second}
		useRecordNetDNS(t, client, stub)
		stub.set(ptrZone(addr), dns.TypePTR, dnsReply{rcode: dns.RcodeSuccess})

		client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
		client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
			AssertProp("reverse_dns.label", "Couldn't check reverse DNS").
			AssertProp("reverse_dns.detail", "DNS lookup timed out. We'll retry on the next check, or choose Check now.").
			AssertPropMissing("reverse_dns.error")
	}
}

func TestIPReverseDNSSkippedIPv4AndIPv6(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	for _, spec := range []struct {
		addr string
		kind string
		want string
	}{
		{"10.0.0.5", "ipv4", "private"},
		{"::1", "ipv6", "loopback"},
	} {
		ip := models.MonitoredIP{TeamID: team.ID, Kind: spec.kind, Address: spec.addr, LastStatus: "unknown"}
		if err := model.Create(client.Context(), &ip); err != nil {
			t.Fatal(err)
		}
		useRecordNetDNS(t, client, &recordDNSStub{})
		client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
		row, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		view := models.ReverseDNSViewFrom(&row)
		if !strings.Contains(strings.ToLower(view.Detail), spec.want) {
			t.Fatalf("detail = %q want %q", view.Detail, spec.want)
		}
		client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
			AssertProp("reverse_dns.label", "Not checked: not a public sending IP").
			AssertProp("reverse_dns.status", "skipped")
	}
}

func TestIPReverseDNSTruncatedPTRNames(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.20", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)

	var answers []dns.RR
	for i := range 12 {
		host := dns.Fqdn("ptr" + itoa(int64(i)) + ".example.com")
		answers = append(answers, &dns.PTR{
			Hdr: dns.RR_Header{Name: ptrZone("93.184.216.20"), Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: host,
		})
	}
	stub.set(ptrZone("93.184.216.20"), dns.TypePTR, dnsReply{rcode: dns.RcodeSuccess, answers: answers})
	for i := range 12 {
		host := dns.Fqdn("ptr" + itoa(int64(i)) + ".example.com")
		stub.set(host, dns.TypeA, dnsReply{
			rcode: dns.RcodeSuccess,
			answers: []dns.RR{&dns.A{
				Hdr: dns.RR_Header{Name: host, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
				A:   net.IPv4(93, 184, 216, 99).To4(),
			}},
		})
	}

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	row, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	view := models.ReverseDNSViewFrom(&row)
	if len(view.PartialCheckedNames) == 0 || view.PartialCheckedNames[0] != "ptr0.example.com" {
		t.Fatalf("partial_checked = %#v", view.PartialCheckedNames)
	}
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("reverse_dns.status", "partial_no_match").
		AssertProp("reverse_dns.label", "No match in the first 10 PTR names").
		AssertProp("reverse_dns.detail", view.Detail).
		AssertProp("reverse_dns.partial_summary", view.PartialSummary).
		AssertPropMissing("reverse_dns.error")
}

func TestIPReverseDNSRefusedDoesNotLeakResolverDetail(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.40", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set(ptrZone("93.184.216.40"), dns.TypePTR, dnsReply{rcode: dns.RcodeRefused})

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	row, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Result.V.Error != "DNS lookup failed" {
		t.Fatalf("stored error = %q", row.Result.V.Error)
	}
	body := client.ActingAs(&user).Get("/monitored-ips/" + itoa(ip.ID)).AssertOK().Body
	if strings.Contains(body, "REFUSED") || strings.Contains(strings.ToLower(body), "rcode") {
		t.Fatalf("leaked resolver detail in page: %s", body)
	}
	client.ActingAs(&user).Get("/monitored-ips/"+itoa(ip.ID)).AssertOK().
		AssertProp("reverse_dns.label", "Couldn't check reverse DNS").
		AssertProp("reverse_dns.detail", "DNS lookup failed. We'll retry on the next check, or choose Check now.")
}

func TestIPReverseDNSJobMissingMonitoredIP(t *testing.T) {
	client := tests.New(t)
	missing := int64(999999)
	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &missing}).AssertFailed()
}

func TestIPReverseDNSCrossTeamCannotViewOtherTeamsRow(t *testing.T) {
	client := tests.New(t)
	userA, _ := member(client, false)
	_, teamB := member(client, false)
	ipB := models.MonitoredIP{TeamID: teamB.ID, Kind: "ipv4", Address: "93.184.216.50", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ipB); err != nil {
		t.Fatal(err)
	}
	row := models.IPReverseDNS{
		MonitoredIPID: ipB.ID,
		CheckedAt:     time.Now().UTC(),
		Result: db.NewJSON(models.IPReverseDNSResult{
			Status: "missing",
		}),
	}
	if err := model.Create(client.Context(), &row); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&userA).Get("/monitored-ips/" + itoa(ipB.ID)).AssertNotFound()
	client.ActingAs(&userA).Post("/monitored-ips/"+itoa(ipB.ID)+"/checks", nil).AssertNotFound()
}

func TestIPReverseDNSUpdatesExistingRow(t *testing.T) {
	client := tests.New(t)
	_, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.9", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	stub := &recordDNSStub{}
	useRecordNetDNS(t, client, stub)
	stub.set(ptrZone("93.184.216.9"), dns.TypePTR, dnsReply{rcode: dns.RcodeNameError})

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	first, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	ptrHost := "mail2.example.com."
	stub.set(ptrZone("93.184.216.9"), dns.TypePTR, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.PTR{
			Hdr: dns.RR_Header{Name: ptrZone("93.184.216.9"), Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 60},
			Ptr: ptrHost,
		}},
	})
	stub.set(dns.Fqdn(ptrHost), dns.TypeA, dnsReply{
		rcode: dns.RcodeSuccess,
		answers: []dns.RR{&dns.A{
			Hdr: dns.RR_Header{Name: dns.Fqdn(ptrHost), Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60},
			A:   net.IPv4(93, 184, 216, 9).To4(),
		}},
	})

	client.Attempt(jobs.CheckIPReverseDNS{MonitoredIPID: &ip.ID}).AssertSucceeded()
	second, err := model.Query[models.IPReverseDNS]().WhereEq("monitored_ip_id", ip.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected update, got new row id %d vs %d", second.ID, first.ID)
	}
	if !second.CheckedAt.After(first.CheckedAt) {
		t.Fatalf("checked_at did not advance: %v -> %v", first.CheckedAt, second.CheckedAt)
	}
	if second.Result.V.Status != "forward_confirmed" {
		t.Fatalf("status = %q", second.Result.V.Status)
	}
}

func TestIPReverseDNSSweepAndCheckNow(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	ip := models.MonitoredIP{TeamID: team.ID, Kind: "ipv4", Address: "93.184.216.30", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &ip); err != nil {
		t.Fatal(err)
	}
	useRecordNetDNS(t, client, &recordDNSStub{})

	queued := queuetest.New(client)
	client.Attempt(jobs.CheckIPReverseDNS{}).AssertSucceeded()
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckIPReverseDNS]) bool {
		return job.Job.MonitoredIPID != nil && *job.Job.MonitoredIPID == ip.ID
	})

	client.ActingAs(&user).Post("/monitored-ips/"+itoa(ip.ID)+"/checks", nil).
		AssertRedirect("/monitored-ips/" + itoa(ip.ID))
	queued.AssertPushed(func(job queuetest.Job[jobs.CheckIPReverseDNS]) bool {
		return job.Job.MonitoredIPID != nil && *job.Job.MonitoredIPID == ip.ID
	})
}

func TestDomainMonitorUnaffectedByIPReverseDNS(t *testing.T) {
	client := tests.New(t)
	user, team := member(client, false)
	domain := models.MonitoredDomain{TeamID: team.ID, Domain: "unchanged.example", LastStatus: "unknown"}
	if err := model.Create(client.Context(), &domain); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/monitored-domains/" + itoa(domain.ID)).AssertOK().
		AssertPropMissing("reverse_dns")
}
