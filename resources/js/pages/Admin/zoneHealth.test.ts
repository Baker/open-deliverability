import { describe, expect, it } from 'vitest';

import { unhealthyDetail, zoneHealthHelp, zoneHealthSummary } from './zoneHealth';

const base = {
    enabled: true,
    zone_health_status: 'unknown',
    zone_health_tested_at: null,
};

describe('zone health copy', () => {
    it('describes healthy, unhealthy, unknown, and skipped states', () => {
        const now = Date.parse('2026-01-01T12:00:00Z');
        expect(
            zoneHealthSummary(
                { ...base, zone_health_status: 'healthy', zone_health_tested_at: '2026-01-01T11:48:00Z' },
                now,
                () => '12 minutes ago',
            ),
        ).toBe('Healthy: answered its test entry 12 minutes ago');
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
        ).toBe('Unhealthy: test entry came back clean · last checked an hour ago');
        expect(zoneHealthSummary({ ...base })).toBe('Not tested yet');
        expect(zoneHealthSummary({ ...base, zone_health_skipped: true, enabled: false })).toContain('turned off');
        expect(zoneHealthSummary({ ...base, zone_health_skipped: true, enabled: true })).toContain('query zone');
    });

    it('maps each unhealthy reason', () => {
        expect(unhealthyDetail('clean')).toBe('test entry came back clean');
        expect(unhealthyDetail('timeout')).toBe('test lookup timed out');
        expect(unhealthyDetail('error')).toBe('test lookup errored');
        expect(unhealthyDetail('policy')).toBe('test lookup was refused');
        expect(unhealthyDetail('wildcard')).toBe('answers listed for everything');
    });

    it('explains unhealthy zones to operators', () => {
        expect(zoneHealthHelp({ ...base, zone_health_status: 'healthy' })).toBeNull();
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'timeout' })).toMatch(
            /monitor results show list trouble/,
        );
        expect(zoneHealthHelp({ ...base, zone_health_status: 'unhealthy', zone_health_reason: 'wildcard' })).toMatch(
            /listing every probe/,
        );
    });
});
