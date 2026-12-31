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

// QueryList runs the same DNSBL lookup the monitor sweep uses for one list.
func QueryList(ctx context.Context, list models.Blocklist, target string) dnsbl.Result {
	resolver := services.From(ctx).DNS
	return queryList(ctx, resolver, list.Kind, list.Zone, queryZoneText(list.QueryZone), target)
}

func queryList(ctx context.Context, resolver dnsbl.Resolver, kind, zone, queryZone, target string) dnsbl.Result {
	lookupZone := zone
	if strings.Trim(strings.TrimSpace(queryZone), ".") != "" {
		lookupZone = queryZone
	}
	host, err := catalog.QueryHost(kind, lookupZone, target)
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
