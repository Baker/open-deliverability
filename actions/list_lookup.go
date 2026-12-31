package actions

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"app/catalog"
	"app/dnsbl"
	"app/dnsbl/resolvers"
	"app/models"
	"app/services"
)

// QueryList runs the DNSBL lookup the monitor sweep uses for one list (dnsbl.Host names).
func QueryList(ctx context.Context, list models.Blocklist, target string) dnsbl.Result {
	resolver := services.From(ctx).DNS
	return queryListMonitor(ctx, resolver, list.Kind, list.Zone, queryZoneText(list.QueryZone), target)
}

func queryListMonitor(ctx context.Context, resolver dnsbl.Resolver, kind, zone, queryZone, target string) dnsbl.Result {
	return dnsbl.Query(ctx, resolver, kind, monitorLookupZone(zone, queryZone), queryZone, target)
}

func monitorLookupZone(zone, queryZone string) string {
	if strings.Trim(strings.TrimSpace(queryZone), ".") != "" {
		return queryZone
	}
	return zone
}

// MonitorLookupHost builds the DNS name monitor sweeps use (dnsbl.Host).
func MonitorLookupHost(kind, zone, queryZone, target string) (string, error) {
	return dnsbl.Host(kind, monitorLookupZone(zone, queryZone), target)
}

// ZoneHealthLookupHost builds the DNS name zone-health probes use (catalog.QueryHost).
func ZoneHealthLookupHost(kind, zone, queryZone, target string) (string, error) {
	return catalog.QueryHost(kind, monitorLookupZone(zone, queryZone), target)
}

// QueryZoneHealthProbe looks up one zone-health probe host (catalog.QueryHost, RFC 5782 IPv6-mapped tests).
func QueryZoneHealthProbe(ctx context.Context, list models.Blocklist, target string) dnsbl.Result {
	resolver := services.From(ctx).DNS
	return queryZoneHealthProbe(ctx, resolver, list.Kind, list.Zone, queryZoneText(list.QueryZone), target)
}

func queryZoneHealthProbe(ctx context.Context, resolver dnsbl.Resolver, kind, zone, queryZone, target string) dnsbl.Result {
	host, err := catalog.QueryHost(kind, monitorLookupZone(zone, queryZone), target)
	if err != nil {
		return dnsbl.Result{Status: dnsbl.Error, Error: "invalid target"}
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	start := time.Now()
	addrs, err := resolver.Lookup(lookupCtx, host)
	result := dnsbl.Interpret(addrs, err)
	result.Duration = time.Since(start)
	if result.Status == dnsbl.Error && err != nil {
		result.Error = lookupFailure(err)
	}
	result.Status, _ = resolvers.Apply(zone, result.Status, result.ReturnCode)
	return result
}

func lookupFailure(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timed out"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.IsTimeout {
			return "timed out"
		}
	}
	return "lookup failed"
}
