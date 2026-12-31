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
            zoneHealthSummary({
                ...base,
                zone_health_status: 'unhealthy',
                zone_health_reason: 'wildcard',
                zone_health_tested_at: '2026-01-01T11:00:00Z',
            }),
        ).toBe('Unhealthy: answers listed for everything');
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
        expect(zoneHealthHelp({ ...base, zone_health_status: 'healthy' })).toBeNull();
    });
});
