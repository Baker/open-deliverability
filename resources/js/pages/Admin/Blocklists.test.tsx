import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Blocklists, { listMatches, testTargetFieldHelp } from './Blocklists';
import { zoneHealthSummary, zoneHealthSummaryParts } from './zoneHealth';

const quiet = {
    id: 1,
    name: 'Spamhaus ZEN',
    zone: 'zen.spamhaus.org',
    kind: 'ipv4',
    enabled: true,
    test_target: '127.0.0.2',
    zone_health_status: 'unknown',
    zone_health_reason: '',
    zone_health_tested_at: null as string | null,
    zone_health_skipped: false,
    zone_health_key_required: false,
    has_query_zone: false,
    query_label: '',
    delist_url: '',
    queries: 10,
    errors: 1,
    average_ms: 20,
};

type ListFixture = typeof quiet;

function page(overrides: Partial<ListFixture> = {}, extra: Partial<ListFixture> = {}) {
    const domain: ListFixture = {
        id: 2,
        name: 'Spamhaus DBL',
        zone: 'dbl.spamhaus.org',
        kind: 'domain',
        enabled: false,
        test_target: 'dbltest.com',
        zone_health_status: 'unknown',
        zone_health_reason: '',
        zone_health_tested_at: null as string | null,
        zone_health_skipped: false,
        zone_health_key_required: false,
        has_query_zone: false,
        query_label: '',
        delist_url: '',
        queries: 0,
        errors: 0,
        average_ms: 0,
        ...extra,
    };
    return renderToStaticMarkup(
        <Blocklists ipv4={[{ ...quiet, ...overrides }]} ipv6={[]} domains={[domain]} problems={[]} />,
    );
}

describe('blocklist admin', () => {
    it('asks before disabling or enabling a list', () => {
        const html = page({});

        expect(html).toContain('Disable Spamhaus ZEN?');
        expect(html).toContain('zen.spamhaus.org is left out of the next check for every account.');
        expect(html).toContain('Enable Spamhaus DBL?');
        expect(html).toContain('rounded-full bg-stone-200');
        expect(html).toContain('>Off<');
        expect(html).toContain('dbl.spamhaus.org is included in the next check for every account.');
        expect(html).toContain('value="false"');
        expect(html).toContain('value="true"');
    });

    it('puts failing lists first and off lists last', () => {
        const row = (name: string, errors: number, enabled: boolean) => ({
            id: name.length,
            name,
            zone: `${name}.example`,
            kind: 'ipv4',
            enabled,
            test_target: '127.0.0.2',
            zone_health_status: 'unknown',
            zone_health_reason: '',
            zone_health_tested_at: null as string | null,
            zone_health_skipped: false,
            zone_health_key_required: false,
            has_query_zone: false,
            query_label: '',
            delist_url: '',
            queries: 10,
            errors,
            average_ms: 1,
        });
        const html = renderToStaticMarkup(
            <Blocklists
                ipv4={[
                    row('Middle', 0, true),
                    row('Zebra', 9, true),
                    row('Alpha', 4, true),
                    row('Aaron', 10, false),
                    row('Beta', 10, false),
                ]}
                ipv6={[]}
                domains={[]}
                problems={[]}
            />,
        );
        const order = ['Alpha', 'Zebra', 'Middle', 'Aaron', 'Beta'].map((name) => html.indexOf(`>${name}<`));
        expect(order.every((index) => index >= 0)).toBe(true);
        expect([...order].sort((a, b) => a - b)).toEqual(order);
    });

    it('renders zone health copy for healthy and unhealthy lists', () => {
        const html = page({
            zone_health_status: 'healthy',
            zone_health_tested_at: '2026-01-01T11:48:00Z',
        });
        const list = {
            ...quiet,
            zone_health_status: 'healthy',
            zone_health_tested_at: '2026-01-01T11:48:00Z',
        };
        const { body, when } = zoneHealthSummaryParts(list);
        expect(html).toContain(body);
        expect(html).toContain(when);
        expect(zoneHealthSummary(list)).toContain(body);
        const bad = page({
            zone_health_status: 'unhealthy',
            zone_health_reason: 'clean',
            zone_health_tested_at: '2026-01-01T11:00:00Z',
        });
        expect(bad).toContain('Unhealthy: 127.0.0.2 came back clean');
        expect(bad).toContain('not listed on this zone');
        expect(page({ zone_health_skipped: true, enabled: false })).toContain('turned off');
    });

    it('colors a zone by its error rate', () => {
        expect(page({ errors: 6 }).includes('font-medium text-red-700')).toBe(true);
        expect(page({ errors: 3 }).includes('font-medium text-amber-700')).toBe(true);
        expect(page({ errors: 2 }).includes('font-medium text-red-700')).toBe(false);
        expect(page({ errors: 2 }).includes('font-medium text-amber-700')).toBe(false);
        expect(page({ queries: 0, errors: 0 }).includes('font-medium text-red-700')).toBe(false);
    });

    it('hides the query zone and treats the field as a secret', () => {
        const html = page({
            has_query_zone: true,
            query_label: '●●●●.zen.spamhaus.org',
            delist_url: 'https://check.spamhaus.org/listed/?searchterm={target}',
        });

        expect(html).toContain('●●●●.zen.spamhaus.org');
        expect(html).not.toContain('Uses a query zone');
        expect(html).toContain('type="password"');
        expect(html).toContain('Leave blank to keep the saved query zone.');
        expect(html).toContain('Remove the saved query zone');
        expect(html).not.toContain('paid.zen.example');
        expect(html).toContain('value="https://check.spamhaus.org/listed/?searchterm={target}"');
        expect(html).not.toContain('<p class="truncate text-sm text-stone-500">');
        expect(html).toContain('Add a list');
        expect(html).toContain('value="ipv4"');
        expect(html).toContain('value="ipv6"');
        expect(html).toContain('IPv6 lists');
        expect(html).toContain('Edit Spamhaus ZEN?');
        expect(html).toContain('Remove Spamhaus ZEN?');
        expect(html).toContain('aria-label="Edit"');
        expect(html).toContain('aria-label="Remove"');
        expect(html).toContain('aria-label="Disable"');
        expect(html).toContain('aria-label="Enable"');
        expect(html).toContain('aria-label="Filter lists"');
        expect(html).toContain('Failing');
    });

    it('charts latency and error rate for the day', () => {
        const html = renderToStaticMarkup(
            <Blocklists
                ipv4={[{ ...quiet, queries: 10, errors: 1, average_ms: 20 }]}
                ipv6={[]}
                domains={[]}
                problems={[]}
                activity={{ day: { '1': { queries: 8, errors: 4, average_ms: 87 } } }}
                trends={{
                    day: [
                        {
                            at: '2026-12-12T04:00:00Z',
                            queries: 8,
                            errors: 4,
                            average_ms: 87,
                            duration_ms: 696,
                        },
                    ],
                }}
            />,
        );

        expect(html).toContain('Latency');
        expect(html).toContain('Error rate');
        expect(html).toContain('87 ms');
        expect(html).toContain('50%');
        expect(html).toContain('30 days');
        expect(html).toContain('Last 24 hours.');
        expect(html).toContain('aria-pressed="true"');
    });

    it('draws a failing list apart from the fleet', () => {
        const html = renderToStaticMarkup(
            <Blocklists
                ipv4={[quiet]}
                ipv6={[]}
                domains={[]}
                problems={[]}
                trends={{
                    day: [
                        {
                            at: '2026-12-12T04:00:00Z',
                            queries: 12,
                            errors: 8,
                            average_ms: 40,
                            duration_ms: 480,
                        },
                    ],
                }}
                standouts={{
                    day: [
                        {
                            id: 9,
                            name: 'URIBL',
                            points: [
                                {
                                    at: '2026-12-12T04:00:00Z',
                                    queries: 8,
                                    errors: 8,
                                    average_ms: 200,
                                    duration_ms: 1600,
                                },
                            ],
                        },
                    ],
                }}
            />,
        );

        expect(html).toContain('All lists');
        expect(html).toContain('URIBL');
        expect(html).toContain('100% · 200 ms');
        expect(html).toContain('bg-red-700');
        expect(html).toContain('50+ ms');
    });

    it('leaves a disabled list off the chart', () => {
        const html = renderToStaticMarkup(
            <Blocklists
                ipv4={[]}
                ipv6={[]}
                domains={[]}
                problems={[]}
                trends={{
                    day: [
                        {
                            at: '2026-12-12T04:00:00Z',
                            queries: 4,
                            errors: 0,
                            average_ms: 40,
                            duration_ms: 160,
                        },
                    ],
                }}
                standouts={{
                    day: [
                        {
                            id: 4,
                            name: 'SpamRATS',
                            enabled: false,
                            points: [
                                {
                                    at: '2026-12-12T04:00:00Z',
                                    queries: 4,
                                    errors: 4,
                                    average_ms: 3800,
                                    duration_ms: 15200,
                                },
                            ],
                        },
                    ],
                }}
            />,
        );

        expect(html).not.toContain('SpamRATS');
        expect(html).not.toContain('3800 ms');
        expect(html).not.toContain('50+ ms');
    });

    it('shows kind-specific test target helper copy', () => {
        expect(testTargetFieldHelp('ipv4')).toContain('127.0.0.2');
        expect(testTargetFieldHelp('ipv6')).toContain('::ffff:7f00:2');
        expect(testTargetFieldHelp('domain')).toContain('TEST');
    });

    it('matches a list by name, zone, and status', () => {
        const zen = { ...quiet, has_query_zone: true, errors: 6 };
        const dbl = {
            ...quiet,
            id: 2,
            name: 'Spamhaus DBL',
            zone: 'dbl.spamhaus.org',
            kind: 'domain',
            enabled: false,
            has_query_zone: false,
            query_label: '',
            errors: 0,
        };

        expect(listMatches(zen, 'SPAM', 'all')).toBe(true);
        expect(listMatches(zen, 'paid.zen', 'all')).toBe(false);
        expect(listMatches(zen, 'dbl', 'all')).toBe(false);
        expect(listMatches(dbl, '', 'disabled')).toBe(true);
        expect(listMatches(zen, '', 'disabled')).toBe(false);
        expect(listMatches(zen, '', 'failing')).toBe(true);
        expect(listMatches({ ...zen, enabled: false }, '', 'failing')).toBe(false);
        expect(listMatches(zen, 'spam', 'enabled')).toBe(true);
        expect(listMatches(dbl, 'spam', 'enabled')).toBe(false);
    });
});
