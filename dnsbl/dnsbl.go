package dnsbl

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"time"

	"app/dnsbl/resolvers"
)

const (
	Listed = "listed"
	Clean  = "clean"
	Error  = "error"
)

type Resolver interface {
	Lookup(ctx context.Context, host string) ([]netip.Addr, error)
}

type Result struct {
	Status     string
	ReturnCode string
	Error      string
	Duration   time.Duration
}

func Query(ctx context.Context, resolver Resolver, kind, zone, queryZone, target string) Result {
	lookupZone := zone
	if strings.Trim(strings.TrimSpace(queryZone), ".") != "" {
		lookupZone = queryZone
	}
	host, err := Host(kind, lookupZone, target)
	if err != nil {
		return Result{Status: Error, Error: "invalid target"}
	}

	lookupCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	start := time.Now()
	addrs, err := resolver.Lookup(lookupCtx, host)
	result := Interpret(addrs, err)
	result.Duration = time.Since(start)
	if result.Status == Error && err != nil {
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
		if dnsErr.IsNotFound {
			return ""
		}
		if dnsErr.IsTimeout {
			return "timed out"
		}
	}
	msg := err.Error()
	if len(msg) > 180 {
		msg = msg[:180]
	}
	return msg
}

func Host(kind, zone, target string) (string, error) {
	zone = strings.Trim(strings.ToLower(strings.TrimSpace(zone)), ".")
	target = strings.TrimSpace(target)
	if zone == "" || target == "" {
		return "", fmt.Errorf("dnsbl: missing zone or target")
	}

	switch kind {
	case "ipv4", "ipv6":
		addr, err := parseIP(target)
		if err != nil {
			return "", err
		}
		if (kind == "ipv4" && !addr.Is4()) || (kind == "ipv6" && addr.Is4()) {
			return "", fmt.Errorf("dnsbl: %s does not match %s", addr, kind)
		}
		reversed, err := reverseIP(addr)
		if err != nil {
			return "", err
		}
		return reversed + "." + zone, nil
	case "domain":
		return strings.Trim(strings.ToLower(target), ".") + "." + zone, nil
	default:
		return "", fmt.Errorf("dnsbl: unknown kind %s", kind)
	}
}

func Interpret(addrs []netip.Addr, lookupErr error) Result {
	if lookupErr != nil {
		var dnsErr *net.DNSError
		if errors.As(lookupErr, &dnsErr) && dnsErr.IsNotFound {
			return Result{Status: Clean}
		}
		return Result{Status: Error}
	}

	var listed, policy string
	for _, addr := range addrs {
		if !inReturnRange(addr) {
			continue
		}
		if isPolicy(addr) {
			if policy == "" {
				policy = addr.String()
			}
			continue
		}
		if listed == "" {
			listed = addr.String()
		}
	}
	if listed != "" {
		return Result{Status: Listed, ReturnCode: listed}
	}
	if policy != "" {
		return Result{Status: Error, ReturnCode: policy}
	}
	if len(addrs) == 0 {
		return Result{Status: Clean}
	}
	return Result{Status: Error, ReturnCode: addrs[0].String()}
}

func Rollup(statuses []string) string {
	if len(statuses) == 0 {
		return "unknown"
	}
	listed, answered := false, false
	for _, status := range statuses {
		switch status {
		case Listed:
			listed = true
		case Clean:
			answered = true
		}
	}
	switch {
	case listed:
		return Listed
	case answered:
		return Clean
	default:
		return Error
	}
}

// IPKind is ipv4 for an IPv4 address, including one written as an IPv4-mapped IPv6 address.
func IPKind(target string) (string, error) {
	addr, err := parseIP(target)
	if err != nil {
		return "", err
	}
	if addr.Is4() {
		return "ipv4", nil
	}
	return "ipv6", nil
}

func parseIP(target string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(strings.TrimSpace(target))
	if err != nil {
		return netip.Addr{}, err
	}
	return addr.Unmap(), nil
}

func reverseIP(addr netip.Addr) (string, error) {
	if addr.Is4() {
		b := addr.As4()
		return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0]), nil
	}
	if !addr.Is6() {
		return "", fmt.Errorf("dnsbl: unsupported address %s", addr)
	}
	b := addr.As16()
	parts := make([]string, 0, 32)
	for i := len(b) - 1; i >= 0; i-- {
		parts = append(parts, fmt.Sprintf("%x", b[i]&0x0f), fmt.Sprintf("%x", b[i]>>4))
	}
	return strings.Join(parts, "."), nil
}

func inReturnRange(addr netip.Addr) bool {
	return addr.Is4() && addr.As4()[0] == 127
}

func isPolicy(addr netip.Addr) bool {
	b := addr.As4()
	return b[0] == 127 && b[1] == 255 && b[2] == 255
}
