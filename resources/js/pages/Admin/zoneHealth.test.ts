import { describe, expect, it } from 'vitest';

import {
    ZONE_HEALTH_STALE_MS,
    zoneHealthHelp,
    zoneHealthIsStale,
    zoneHealthStaleHelp,
    zoneHealthSummary,
} from './zoneHealth';

const base = {
    enabled: true,
    test_target: '127.0.0.2',
    zone_health_status: 'unknown',
    zone_health_tested_at: null as string | null,
    zone_health_key_required: false,
};

describe('zone health copy', () => {
    it('describes healthy, unhealthy, unknown, skipped, wildcard, and stale states', () => {
        const now = Date.parse('2026-01-01T12:00:00Z');
        expect(
            zoneHealthSummary(
                { ...base, zone_health_status: 'healthy', zone_health_tested_at: '2026-01-01T11:48:00Z' },
                now,
                () => '12 minutes ago',
            ),
        ).toBe('Healthy: 127.0.0.2 answered listed 12 minutes ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'wildcard',
                    zone_health_tested_at: '2026-01-01T11:00:00Z',
                },
                now,
                () => '5 minutes ago',
            ),
        ).toBe('Unhealthy: answers listed for everything · 5 minutes ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'healthy',
                    zone_health_reason: 'wildcard_uncheck',
                    zone_health_tested_at: '2026-01-01T11:55:00Z',
                },
                now,
                () => '5 minutes ago',
            ),
        ).toBe("Couldn't check for a wildcard (negative test didn't answer) · 5 minutes ago");
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'clean',
                    zone_health_tested_at: '2026-01-01T11:00:00Z',
                },
                now,
                () => 'an hour ago',
            ),
        ).toBe('Unhealthy: 127.0.0.2 came back clean · an hour ago');
        expect(zoneHealthSummary({ ...base })).toContain('Not tested yet');
        expect(zoneHealthSummary({ ...base })).toContain('hourly');
        expect(zoneHealthSummary({ ...base, zone_health_skipped: true, enabled: false })).toContain('turned off');
        const staleAt = new Date(now - ZONE_HEALTH_STALE_MS - 60_000).toISOString();
        expect(zoneHealthIsStale({ ...base, zone_health_tested_at: staleAt }, now)).toBe(true);
        expect(zoneHealthStaleHelp({ ...base, zone_health_tested_at: staleAt }, now)).toMatch(/more than 2 hours old/);
    });

    it('tailors unhealthy guidance by reason and keyed lists', () => {
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'wildcard' })).toMatch(
            /Every monitor on this list/,
        );
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'clean' })).toMatch(
            /not listed on this zone/,
        );
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'timeout' })).toMatch(
            /timed out/,
        );
        expect(
            zoneHealthHelp({
                ...base,
                zone_health_status: 'unhealthy',
                zone_health_reason: 'timeout',
                zone_health_key_required: true,
            }),
        ).toMatch(/API key/);
        expect(
            zoneHealthHelp({ ...base, zone_health_status: 'healthy', zone_health_reason: 'wildcard_uncheck' }),
        ).toMatch(/negative check failed/);
        expect(zoneHealthHelp({ ...base, zone_health_status: 'healthy' })).toBeNull();
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unknown' })).toBeNull();
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'error' })).toMatch(
            /lookup failed/,
        );
        expect(
            zoneHealthHelp({
                ...base,
                zone_health_status: 'unhealthy',
                zone_health_reason: 'error',
                zone_health_key_required: true,
            }),
        ).toMatch(/API key/);
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'policy' })).toMatch(
            /refused the lookup/,
        );
        expect(
            zoneHealthHelp({
                ...base,
                zone_health_status: 'unhealthy',
                zone_health_reason: 'policy',
                zone_health_key_required: true,
            }),
        ).toMatch(/API key/);
        expect(
            zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'something-else' }),
        ).toMatch(/did not behave as expected/);
        expect(
            zoneHealthHelp({
                ...base,
                zone_health_status: 'unhealthy',
                zone_health_reason: 'something-else',
                zone_health_key_required: true,
            }),
        ).toMatch(/API key/);
    });

    it('uses wildcard uncertainty copy for each negative-probe failure stored as wildcard_uncheck', () => {
        const now = Date.parse('2026-01-01T12:00:00Z');
        const testedAt = '2026-01-01T11:55:00Z';
        const message = zoneHealthSummary(
            {
                ...base,
                zone_health_status: 'healthy',
                zone_health_reason: 'wildcard_uncheck',
                zone_health_tested_at: testedAt,
            },
            now,
        );
        expect(message).toBe("Couldn't check for a wildcard (negative test didn't answer) · 5 minutes ago");
    });

    it('formats relative times and default unhealthy outcomes', () => {
        const now = Date.parse('2026-01-02T12:00:00Z');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'timeout',
                    zone_health_tested_at: '2026-01-02T11:59:00Z',
                },
                now,
            ),
        ).toBe('Unhealthy: 127.0.0.2 timed out · 1 minute ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'error',
                    zone_health_tested_at: '2026-01-02T10:00:00Z',
                },
                now,
            ),
        ).toBe('Unhealthy: 127.0.0.2 errored · 2 hours ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'policy',
                    zone_health_tested_at: '2025-12-30T12:00:00Z',
                },
                now,
            ),
        ).toBe('Unhealthy: 127.0.0.2 was refused · 3 days ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    test_target: '  ',
                    zone_health_status: 'healthy',
                    zone_health_tested_at: '2026-01-02T11:30:00Z',
                },
                now,
            ),
        ).toBe('Healthy: test entry answered listed 30 minutes ago');
        expect(
            zoneHealthSummary(
                {
                    ...base,
                    zone_health_status: 'unhealthy',
                    zone_health_reason: 'odd',
                    zone_health_tested_at: '2026-01-02T11:00:00Z',
                },
                now,
            ),
        ).toContain('did not come back listed');
        expect(zoneHealthSummary({ ...base, zone_health_skipped: true, has_query_zone: false })).toContain(
            'skip keyed lists',
        );
    });
});
