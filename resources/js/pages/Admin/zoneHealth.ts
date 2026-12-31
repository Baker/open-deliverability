export type ZoneHealthList = {
    zone_health_status: string;
    zone_health_reason?: string;
    zone_health_tested_at?: string | null;
    zone_health_skipped?: boolean;
    enabled: boolean;
    has_query_zone?: boolean;
};

export function zoneHealthSummary(
    list: ZoneHealthList,
    now = Date.now(),
    formatWhen: (ms: number) => string = formatRelativeTime,
): string {
    if (list.zone_health_skipped) {
        if (!list.enabled) {
            return 'Zone health checks skip lists that are turned off.';
        }
        return 'Zone health checks skip keyed lists until a query zone is saved.';
    }
    if (list.zone_health_status === 'unknown' || !list.zone_health_tested_at) {
        return 'Not tested yet';
    }
    const when = formatWhen(now - Date.parse(list.zone_health_tested_at));
    if (list.zone_health_status === 'healthy') {
        return `Healthy: answered its test entry ${when}`;
    }
    if (list.zone_health_status === 'unhealthy') {
        return `Unhealthy: ${unhealthyDetail(list.zone_health_reason)} · last checked ${when}`;
    }
    return 'Not tested yet';
}

export function unhealthyDetail(reason?: string): string {
    switch (reason) {
        case 'clean':
            return 'test entry came back clean';
        case 'timeout':
            return 'test lookup timed out';
        case 'error':
            return 'test lookup errored';
        case 'policy':
            return 'test lookup was refused';
        case 'wildcard':
            return 'answers listed for everything';
        default:
            return 'test entry did not come back listed';
    }
}

export function zoneHealthHelp(list: ZoneHealthList): string | null {
    if (list.zone_health_status !== 'unhealthy' || list.zone_health_skipped) {
        return null;
    }
    if (list.zone_health_reason === 'wildcard') {
        return 'This zone is listing every probe, including addresses that should stay clean. Treat its hit as unreliable until the operator fixes the list.';
    }
    return 'This list’s monitor results show list trouble, not a clean IP or domain. Check the API key or query access, try another resolver, or turn the list off until the operator fixes the zone.';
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
