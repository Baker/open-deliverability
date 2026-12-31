export type ZoneHealthList = {
    zone_health_status: string;
    zone_health_reason?: string;
    zone_health_tested_at?: string | null;
    zone_health_skipped?: boolean;
    zone_health_key_required?: boolean;
    test_target: string;
    enabled: boolean;
    has_query_zone?: boolean;
    zone?: string;
};

/** Two missed hourly runs (~2 hours). */
export const ZONE_HEALTH_STALE_MS = 2 * 60 * 60 * 1000;

export function zoneHealthIsStale(list: ZoneHealthList, now = Date.now()): boolean {
    if (list.zone_health_skipped || !list.zone_health_tested_at) {
        return false;
    }
    return now - Date.parse(list.zone_health_tested_at) > ZONE_HEALTH_STALE_MS;
}

export type ZoneHealthSummaryParts = {
    body: string;
    when: string | null;
    /** Separator before relative time in the UI (plain healthy uses a space). */
    whenSeparator: ' ' | ' · ';
};

export function zoneHealthSummaryParts(
    list: ZoneHealthList,
    now = Date.now(),
    formatWhen: (ms: number) => string = formatRelativeTime,
): ZoneHealthSummaryParts {
    if (list.zone_health_skipped) {
        if (!list.enabled) {
            return { body: 'Zone health checks skip lists that are turned off.', when: null, whenSeparator: ' ' };
        }
        return {
            body: 'Zone health checks skip keyed lists until a query zone is saved.',
            when: null,
            whenSeparator: ' ',
        };
    }
    if (list.zone_health_status === 'unknown' || !list.zone_health_tested_at) {
        return { body: 'Not tested yet. Zone health checks run hourly.', when: null, whenSeparator: ' ' };
    }
    const target = displayTarget(list.test_target);
    const when = formatWhen(now - Date.parse(list.zone_health_tested_at));
    if (list.zone_health_status === 'healthy') {
        if (list.zone_health_reason === 'wildcard_uncheck') {
            return {
                body: "Couldn't check for a wildcard (negative test didn't answer)",
                when,
                whenSeparator: ' · ',
            };
        }
        return { body: `Healthy: ${target} answered listed`, when, whenSeparator: ' ' };
    }
    if (list.zone_health_status === 'unhealthy') {
        if (list.zone_health_reason === 'wildcard') {
            return { body: 'Unhealthy: answers listed for everything', when, whenSeparator: ' · ' };
        }
        return {
            body: `Unhealthy: ${target} ${unhealthyOutcome(list.zone_health_reason)}`,
            when,
            whenSeparator: ' · ',
        };
    }
    return { body: 'Not tested yet. Zone health checks run hourly.', when: null, whenSeparator: ' ' };
}

export function zoneHealthSummary(
    list: ZoneHealthList,
    now = Date.now(),
    formatWhen: (ms: number) => string = formatRelativeTime,
): string {
    const { body, when, whenSeparator } = zoneHealthSummaryParts(list, now, formatWhen);
    if (!when) {
        return body;
    }
    return `${body}${whenSeparator}${when}`;
}

function unhealthyOutcome(reason?: string): string {
    switch (reason) {
        case 'clean':
            return 'came back clean';
        case 'timeout':
            return 'timed out';
        case 'error':
            return 'errored';
        case 'policy':
            return 'was refused';
        default:
            return 'did not come back listed';
    }
}

export function zoneHealthStaleHelp(list: ZoneHealthList, now = Date.now()): string | null {
    if (!zoneHealthIsStale(list, now)) {
        return null;
    }
    return 'This result is more than 2 hours old. Wait for the next hourly check, or confirm the zone still answers correctly.';
}

export function zoneHealthHelp(list: ZoneHealthList): string | null {
    if (list.zone_health_skipped) {
        return null;
    }
    if (list.zone_health_status === 'healthy') {
        if (list.zone_health_reason === 'wildcard_uncheck') {
            return 'The test entry responded listed, but the negative check failed before we could rule out a wildcard zone. Try again on the next hourly run or check DNS to the zone.';
        }
        return null;
    }
    if (list.zone_health_status !== 'unhealthy') {
        return null;
    }
    const keyed = Boolean(list.zone_health_key_required);
    switch (list.zone_health_reason) {
        case 'wildcard':
            return 'Every monitor on this list will read as listed until the list is fixed or turned off.';
        case 'clean':
            return 'The test target is not listed on this zone. Confirm the target with the list operator or choose a documented test entry.';
        case 'timeout':
            if (keyed) {
                return 'The lookup timed out. Confirm the query zone and API key, then try another resolver if DNS to the zone is slow.';
            }
            return 'The lookup timed out. Try another resolver or check that DNS can reach this zone.';
        case 'error':
            if (keyed) {
                return 'The lookup failed. Check the public zone, query zone, and API key, then try again.';
            }
            return 'The lookup failed. Check the zone name and try again.';
        case 'policy':
            if (keyed) {
                return 'The zone refused the lookup. Confirm the query zone and API key match what the operator documents.';
            }
            return 'The zone refused the lookup. The list may be blocking your resolver or query pattern.';
        default:
            if (keyed) {
                return 'The test probe did not behave as expected. Check the query zone and API key, or turn the list off until the operator fixes the zone.';
            }
            return 'The test probe did not behave as expected. Try another resolver or turn the list off until the operator fixes the zone.';
    }
}

function displayTarget(target: string): string {
    const trimmed = target.trim();
    return trimmed || 'test entry';
}

function formatRelativeTime(ms: number): string {
    const minutes = Math.max(1, Math.round(ms / 60_000));
    if (minutes < 60) {
        return `${minutes} minute${minutes === 1 ? '' : 's'} ago`;
    }
    const hours = Math.round(minutes / 60);
    if (hours < 48) {
        return `${hours} hour${hours === 1 ? '' : 's'} ago`;
    }
    const days = Math.round(hours / 24);
    return `${days} day${days === 1 ? '' : 's'} ago`;
}
