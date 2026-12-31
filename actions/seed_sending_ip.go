package actions

import (
	"context"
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
	if err != nil {
		return false
	}
	parsed = parsed.Unmap()
	if !parsed.IsValid() || parsed.IsUnspecified() {
		return false
	}
	if parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast() || parsed.IsMulticast() {
		return false
	}
	if parsed.Is4() && seedSendingIPCGNAT(parsed) {
		return false
	}
	return true
}

func seedSendingIPCGNAT(addr netip.Addr) bool {
	if !addr.Is4() {
		return false
	}
	b := addr.As4()
	return b[0] == 100 && b[1] >= 64 && b[1] <= 127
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
	return saveSeedSendingFCrDNS(ctx, test, result)
}

func seedSendingIPForCheck(test *models.SeedTest) *models.SeedSendingIP {
	if test.Diagnostics != nil && test.Diagnostics.V.SendingIP != nil {
		return test.Diagnostics.V.SendingIP
	}
	return RecordSeedSendingIPFromAuth(test.AuthenticationResults.V)
}

func saveSeedSendingFCrDNS(ctx context.Context, test *models.SeedTest, result dnsbl.FCrDNSResult) error {
	now := date.Now(ctx)
	stored := models.SeedSendingIPFCrDNS{
		Status:    result.Status.String(),
		CheckedAt: now,
	}
	if len(result.Names) > 0 {
		stored.PTRNames = append([]string(nil), result.Names...)
	}
	if result.Confirmed != "" {
		stored.ConfirmedPTR = result.Confirmed
	}
	unchecked := len(result.Names) - len(result.Forwards)
	if unchecked < 0 {
		unchecked = 0
	}
	if unchecked > 0 {
		stored.UncheckedPTR = unchecked
	}
	if result.Status == dnsbl.FCrDNSError {
		stored.ErrorMessage = seedFCrDNSErrorMessage(result)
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

func seedFCrDNSErrorMessage(result dnsbl.FCrDNSResult) string {
	if result.FailedStage == "ptr" {
		return sanitizeRecordLookupFailure(result.Err, result.ErrReason)
	}
	for _, fwd := range result.Forwards {
		if fwd.IsTimeout() || fwd.Outcome == dnsbl.OutcomeError {
			return sanitizeRecordLookupFailure(fwd.Err, fwd.ErrReason)
		}
	}
	return "DNS lookup failed."
}

func sanitizeRecordLookupFailure(err error, errReason string) string {
	reason := strings.ToLower(strings.TrimSpace(errReason))
	if reason == "" && err != nil {
		reason = strings.ToLower(err.Error())
	}
	if strings.Contains(reason, "timeout") || strings.Contains(reason, "timed out") {
		return "timed out"
	}
	if strings.Contains(reason, "server failure") || strings.Contains(reason, "servfail") {
		return "server failure"
	}
	return "DNS lookup failed."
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
	fc := ip.FCrDNS
	item := map[string]any{
		"state":       "ready",
		"status":      fc.Status,
		"label":       seedFCrDNSLabel(fc.Status),
		"explanation": seedFCrDNSExplanation(fc.Status),
		"checked_at":  fc.CheckedAt,
	}
	if len(fc.PTRNames) > 0 {
		item["ptr_names"] = fc.PTRNames
	}
	if fc.UncheckedPTR > 0 {
		item["unchecked_ptr"] = fc.UncheckedPTR
	}
	if fc.ConfirmedPTR != "" {
		item["confirmed_ptr"] = fc.ConfirmedPTR
	}
	if fc.Status == string(dnsbl.FCrDNSError) {
		if msg := fc.ErrorMessage; msg != "" {
			item["error_message"] = msg
		}
		item["retry_hint"] = seedFCrDNSRetryHint()
	}
	out["fcrdns"] = item
	return out
}

func seedFCrDNSLabel(status string) string {
	switch status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		return "Reverse DNS confirmed"
	case string(dnsbl.FCrDNSMissing):
		return "No reverse DNS (PTR) record"
	case string(dnsbl.FCrDNSMismatch):
		return "Reverse DNS does not match this IP"
	case string(dnsbl.FCrDNSError):
		return "Couldn't check reverse DNS"
	case string(dnsbl.FCrDNSSkipped):
		return "Not checked: private or local IP"
	default:
		return status
	}
}

func seedFCrDNSExplanation(status string) string {
	switch status {
	case string(dnsbl.FCrDNSForwardConfirmed):
		return "This IP's PTR name resolves back to it (forward-confirmed reverse DNS)."
	case string(dnsbl.FCrDNSMissing):
		return "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname."
	case string(dnsbl.FCrDNSMismatch):
		return "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname, or update that hostname's A/AAAA record to point to this IP."
	case string(dnsbl.FCrDNSError):
		return ""
	case string(dnsbl.FCrDNSSkipped):
		return ""
	default:
		return ""
	}
}

func seedFCrDNSRetryHint() string {
	return "Send another seed test from this IP to check again."
}

// AttachSeedSendingIP adds sending IP diagnostics to a new seed test document.
func AttachSeedSendingIP(diag *models.SeedTestDiagnostics, auth map[string]any) {
	if diag == nil {
		return
	}
	diag.SendingIP = RecordSeedSendingIPFromAuth(auth)
}
