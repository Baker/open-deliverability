package commands

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/catalog"
	"app/models"
	"app/services"
)

// BlocklistsZoneHealthDemo runs zone-health probes with a fake resolver for local screenshots.
type BlocklistsZoneHealthDemo struct{}

func (*BlocklistsZoneHealthDemo) Name() string { return "blocklists:zone-health-demo" }
func (*BlocklistsZoneHealthDemo) Description() string {
	return "Run zone-health probes with a fake resolver and seed admin screenshot states (local only)"
}

type demoDNS struct {
	hosts    map[string][]netip.Addr
	timeout  map[string]bool
	failures map[string]bool
}

func (d demoDNS) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	if d.timeout[host] {
		return nil, context.DeadlineExceeded
	}
	if d.failures[host] {
		return nil, errors.New("lookup failed")
	}
	if addrs, ok := d.hosts[host]; ok {
		return addrs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func (*BlocklistsZoneHealthDemo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env != config.Local {
		return fmt.Errorf("blocklists:zone-health-demo only runs when APP_ENV is local")
	}

	if err := repairAllTestTargets(ctx); err != nil {
		return err
	}

	listed := []netip.Addr{netip.MustParseAddr("127.0.0.2")}
	policyListed := []netip.Addr{netip.MustParseAddr("127.0.0.1")}

	type scenario struct {
		zone    string
		kind    string
		setup   func(*demoDNS, models.Blocklist) error
		after   func(context.Context, *models.Blocklist) error
		disable bool
		noKey   bool
		unknown bool
	}
	scenarios := []scenario{
		{
			zone: "zen.spamhaus.org",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				return markZoneHealthProbes(d, list, listed, nil)
			},
		},
		{
			zone: "zen.spamhaus.org",
			kind: "ipv6",
			setup: func(d *demoDNS, list models.Blocklist) error {
				return markZoneHealthProbes(d, list, listed, nil)
			},
		},
		{
			zone: "dnsbl.dronebl.org",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				return markZoneHealthProbes(d, list, listed, listed)
			},
		},
		{
			zone: "all.s5h.net",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				if err := markZoneHealthProbes(d, list, listed, nil); err != nil {
					return err
				}
				negTarget := catalog.NegativeTestTarget(list.Zone, list.Kind)
				negHost, err := catalog.QueryHost(list.Kind, list.Zone, negTarget)
				if err != nil {
					return err
				}
				d.timeout[negHost] = true
				return nil
			},
		},
		{
			zone: "bl.spamcop.net",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				return markZoneHealthProbes(d, list, nil, nil)
			},
		},
		{
			zone: "b.barracudacentral.org",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				if err := markZoneHealthProbes(d, list, nil, nil); err != nil {
					return err
				}
				posTarget := catalog.RepairTestTarget(list.Zone, list.Kind, list.TestTarget)
				posHost, err := catalog.QueryHost(list.Kind, list.Zone, posTarget)
				if err != nil {
					return err
				}
				d.timeout[posHost] = true
				return nil
			},
			after: func(ctx context.Context, list *models.Blocklist) error {
				stale := time.Now().Add(-3 * time.Hour)
				return model.Update(ctx, list, db.Values{"zone_health_tested_at": stale})
			},
		},
		{
			zone: "psbl.surriel.com",
			kind: "ipv4",
			setup: func(d *demoDNS, list models.Blocklist) error {
				if err := markZoneHealthProbes(d, list, nil, nil); err != nil {
					return err
				}
				posTarget := catalog.RepairTestTarget(list.Zone, list.Kind, list.TestTarget)
				posHost, err := catalog.QueryHost(list.Kind, list.Zone, posTarget)
				if err != nil {
					return err
				}
				d.failures[posHost] = true
				return nil
			},
		},
		{
			zone: "multi.uribl.com",
			kind: "domain",
			setup: func(d *demoDNS, list models.Blocklist) error {
				return markZoneHealthProbes(d, list, policyListed, nil)
			},
		},
		{zone: "multi.surbl.org", kind: "domain", unknown: true},
		{zone: "dbl.spamhaus.org", kind: "domain", disable: true},
		{zone: "black.mail.abusix.zone", kind: "ipv4", noKey: true},
	}

	for _, scenario := range scenarios {
		list, err := model.Query[models.Blocklist]().WhereEq("zone", scenario.zone).WhereEq("kind", scenario.kind).First(ctx)
		if err != nil {
			return err
		}
		if scenario.disable {
			if err := model.Update(ctx, &list, db.Values{"enabled": false}); err != nil {
				return err
			}
		} else {
			if err := model.Update(ctx, &list, db.Values{"enabled": true}); err != nil {
				return err
			}
		}
		if scenario.noKey {
			if err := model.Update(ctx, &list, db.Values{"query_zone": nil}); err != nil {
				return err
			}
		}
		if scenario.unknown {
			if err := model.Update(ctx, &list, db.Values{
				"zone_health_status":    models.ZoneHealthUnknown,
				"zone_health_reason":    nil,
				"zone_health_tested_at": nil,
			}); err != nil {
				return err
			}
			continue
		}
		resolver := &demoDNS{hosts: map[string][]netip.Addr{}, timeout: map[string]bool{}, failures: map[string]bool{}}
		if scenario.setup != nil {
			if err := scenario.setup(resolver, list); err != nil {
				return err
			}
		}
		services.From(ctx).DNS = resolver
		if err := actions.ProbeZoneHealth(ctx, &list); err != nil {
			return err
		}
		if scenario.after != nil {
			if err := scenario.after(ctx, &list); err != nil {
				return err
			}
		}
	}

	c.Success("Zone-health demo rows probed with fake DNS.")
	return nil
}

func repairAllTestTargets(ctx context.Context) error {
	lists, err := model.Query[models.Blocklist]().Get(ctx)
	if err != nil {
		return err
	}
	for _, list := range lists {
		want := catalog.RepairTestTarget(list.Zone, list.Kind, list.TestTarget)
		if want == list.TestTarget {
			continue
		}
		if err := model.Update(ctx, &list, db.Values{"test_target": want}); err != nil {
			return err
		}
	}
	return nil
}

func markZoneHealthProbes(d *demoDNS, list models.Blocklist, positive, negative []netip.Addr) error {
	posTarget := catalog.RepairTestTarget(list.Zone, list.Kind, list.TestTarget)
	negTarget := catalog.NegativeTestTarget(list.Zone, list.Kind)
	posHost, err := catalog.QueryHost(list.Kind, list.Zone, posTarget)
	if err != nil {
		return err
	}
	negHost, err := catalog.QueryHost(list.Kind, list.Zone, negTarget)
	if err != nil {
		return err
	}
	if positive != nil {
		d.hosts[posHost] = positive
	}
	if negative != nil {
		d.hosts[negHost] = negative
	}
	return nil
}
