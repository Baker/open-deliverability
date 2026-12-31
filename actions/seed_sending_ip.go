package actions

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dnsbl"
	"app/models"
	"app/services"
)

const seedSendingIPUnknown = "unknown"

// RecordSeedSendingIPFromAuth stores the SPF client IP from webhook authentication results.
func RecordSeedSendingIPFromAuth(auth map[string]any) *models.SeedSendingIP {
	addr, family, ok := sendingIPFromAuth(auth)
	if !ok {
		return &models.SeedSendingIP{Address: seedSendingIPUnknown}
	}
	return &models.SeedSendingIP{Address: addr, Family: family}
}

func sendingIPFromAuth(auth map[string]any) (address, family string, ok bool) {
	spf := mapValue(auth, "spf")
	raw := strings.TrimSpace(stringField(spf, "ip_address"))
	if raw == "" {
		return "", "", false
	}
	parsed, err := netip.ParseAddr(raw)
	if err != nil || !parsed.IsValid() {
		return "", "", false
	}
	parsed = parsed.Unmap()
	kind, err := dnsbl.IPKind(parsed.String())
	if err != nil {
		return "", "", false
	}
	return parsed.String(), kind, true
}

// ShouldEnqueueSeedSendingFCrDNS reports whether the FCrDNS job should run for this seed test
// (first ingest or a provider retry before a result is stored).
func ShouldEnqueueSeedSendingFCrDNS(test *models.SeedTest) bool {
	ip := seedSendingIPForCheck(test)
	if ip == nil || ip.Address == seedSendingIPUnknown || ip.FCrDNS != nil {
		return false
	}
	parsed, err := netip.ParseAddr(ip.Address)
	return err == nil && parsed.IsValid()
}

// CheckSeedSendingFCrDNS runs forward-confirmed rDNS for the stored sending IP and saves it on diagnostics.
func CheckSeedSendingFCrDNS(ctx context.Context, test *models.SeedTest) error {
	ip := seedSendingIPForCheck(test)
	if ip == nil || ip.Address == seedSendingIPUnknown {
		return nil
	}
	parsed, err := netip.ParseAddr(ip.Address)
	if err != nil {
		return nil
	}
	lookup := services.From(ctx).DNSRecords
	result := dnsbl.ForwardConfirmedReverseDNS(ctx, lookup, parsed)
	return saveSeedSendingFCrDNS(ctx, test, parsed, result)
}

func seedSendingIPForCheck(test *models.SeedTest) *models.SeedSendingIP {
	if test.Diagnostics != nil && test.Diagnostics.V.SendingIP != nil {
		return test.Diagnostics.V.SendingIP
	}
	return RecordSeedSendingIPFromAuth(test.AuthenticationResults.V)
}

func saveSeedSendingFCrDNS(ctx context.Context, test *models.SeedTest, addr netip.Addr, result dnsbl.FCrDNSResult) error {
	now := date.Now(ctx)
	stored := models.SeedSendingIPFCrDNS{
		CheckedAt: now,
		Result:    models.IPReverseDNSResultFrom(addr, result),
	}

	diag := models.SeedTestDiagnostics{Version: 1}
	if test.Diagnostics != nil {
		diag = test.Diagnostics.V
	}
	if diag.SendingIP == nil {
		diag.SendingIP = seedSendingIPForCheck(test)
	}
	if diag.SendingIP == nil {
		diag.SendingIP = &models.SeedSendingIP{Address: seedSendingIPUnknown}
	}
	diag.SendingIP.FCrDNS = &stored
	encoded := db.NewJSON(diag)
	test.Diagnostics = &encoded
	return model.Save(ctx, test)
}

// PresentSeedSendingIP shapes sending IP and FCrDNS for the seed test page.
func PresentSeedSendingIP(test *models.SeedTest) map[string]any {
	var ip *models.SeedSendingIP
	if test.Diagnostics != nil && test.Diagnostics.V.SendingIP != nil {
		ip = test.Diagnostics.V.SendingIP
	}
	if ip == nil {
		ip = RecordSeedSendingIPFromAuth(test.AuthenticationResults.V)
	}
	if ip == nil {
		ip = &models.SeedSendingIP{Address: seedSendingIPUnknown}
	}
	out := map[string]any{
		"recorded": true,
		"address":  ip.Address,
	}
	if ip.Address != seedSendingIPUnknown && ip.Family != "" {
		out["family"] = ip.Family
	}
	if ip.FCrDNS == nil {
		if ip.Address == seedSendingIPUnknown {
			return out
		}
		out["fcrdns"] = map[string]any{"state": "pending"}
		return out
	}
	out["fcrdns"] = presentSeedSendingFCrDNS(ip.FCrDNS)
	return out
}

func presentSeedSendingFCrDNS(fc *models.SeedSendingIPFCrDNS) map[string]any {
	row := &models.IPReverseDNS{
		CheckedAt: fc.CheckedAt,
		Result:    db.NewJSON(fc.Result),
	}
	view := models.ReverseDNSViewFrom(row)
	out := map[string]any{"state": "ready"}
	if view == nil {
		return out
	}
	raw, err := json.Marshal(view)
	if err != nil {
		return out
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		return out
	}
	for k, v := range fields {
		out[k] = v
	}
	if override := seedSendingOverrideFCrDNSDetail(fc.Result); override != "" {
		out["detail"] = override
	}
	if view.Status == string(dnsbl.FCrDNSError) {
		out["retry_hint"] = seedSendingFCrDNSRetryHint()
	}
	return out
}

func seedSendingFCrDNSRetryHint() string {
	return "Send another seed test from this IP to check again."
}

// AttachSeedSendingIP adds sending IP diagnostics to a new seed test document.
func AttachSeedSendingIP(diag *models.SeedTestDiagnostics, auth map[string]any) {
	if diag == nil {
		return
	}
	diag.SendingIP = RecordSeedSendingIPFromAuth(auth)
}
