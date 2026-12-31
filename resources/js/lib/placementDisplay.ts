export type PlacementCounts = Record<string, number>;

const gmailTabKeys = ['promotions', 'social', 'updates'] as const;

export function providerLabel(provider: string): string {
    if (provider === 'gmail') return 'Gmail';
    if (provider === 'outlook') return 'Outlook';
    if (provider === 'imap') return 'Other mailboxes (IMAP)';
    return provider;
}

export function gmailTabsCount(counts: PlacementCounts): number {
    return gmailTabKeys.reduce((sum, key) => sum + (counts[key] ?? 0), 0);
}

/** Display order for dashboard lines: inbox, Gmail tabs, spam, missing, pending, error. */
export const dashboardBucketDefs = [
    { key: 'inbox', label: 'inbox' },
    { key: 'gmail_tabs', label: 'tabs', aggregate: gmailTabKeys },
    { key: 'spam', label: 'spam' },
    { key: 'missing', label: 'missing' },
    { key: 'pending', label: 'pending' },
    { key: 'error', label: 'error' },
] as const;

export type DisplayBucket = {
    key: string;
    label: string;
    count: number;
    rateTenths: number;
};

export function bucketCount(counts: PlacementCounts, key: string, aggregate?: readonly string[]): number {
    if (aggregate) {
        return aggregate.reduce((sum, part) => sum + (counts[part] ?? 0), 0);
    }
    return counts[key] ?? 0;
}

/** Largest-remainder rounding in tenths of a percent so displayed shares sum to 100.0%. */
export function displayBuckets(counts: PlacementCounts, total: number, defs = dashboardBucketDefs): DisplayBucket[] {
    if (total <= 0) {
        return [];
    }
    const raw = defs.map((def) => {
        const count = bucketCount(counts, def.key, 'aggregate' in def ? def.aggregate : undefined);
        const exact = (count * 1000) / total;
        return {
            key: def.key,
            label: def.label,
            count,
            exact,
            floor: Math.floor(exact),
            remainder: exact - Math.floor(exact),
        };
    });
    const visible = raw.filter((row) => row.count > 0);
    if (visible.length === 0) {
        return [];
    }
    let assigned = visible.reduce((sum, row) => sum + row.floor, 0);
    let slots = 1000 - assigned;
    const order = [...visible].sort((a, b) => b.remainder - a.remainder || b.count - a.count);
    for (let i = 0; slots > 0 && i < order.length; i++, slots--) {
        order[i % order.length].floor += 1;
    }
    const rateByKey = new Map(visible.map((row) => [row.key, row.floor]));
    return raw
        .filter((row) => row.count > 0)
        .map((row) => ({
            key: row.key,
            label: row.label,
            count: row.count,
            rateTenths: rateByKey.get(row.key) ?? 0,
        }));
}

export function formatShareTenths(rateTenths: number, count: number): string {
    if (count <= 0) {
        return '0%';
    }
    if (rateTenths < 1) {
        return '<0.1%';
    }
    if (rateTenths % 10 === 0) {
        return `${rateTenths / 10}%`;
    }
    return `${(rateTenths / 10).toFixed(1)}%`;
}

export function placementDashboardText(counts: PlacementCounts, total: number): string {
    return displayBuckets(counts, total)
        .map((row) => `${row.count} ${row.label} (${formatShareTenths(row.rateTenths, row.count)})`)
        .join(', ');
}

export function sumDisplayTenths(counts: PlacementCounts, total: number, defs = dashboardBucketDefs): number {
    return displayBuckets(counts, total, defs).reduce((sum, row) => sum + row.rateTenths, 0);
}

const statusKeys = ['inbox', 'promotions', 'social', 'updates', 'spam', 'missing', 'pending', 'error'] as const;

/** Largest-remainder rates per placement status (tenths of a percent), for detail rows and panels. */
export function displayRatesByStatus(
    counts: PlacementCounts,
    total: number,
    keys: readonly string[] = statusKeys,
): Map<string, number> {
    if (total <= 0) {
        return new Map();
    }
    const raw = keys.map((key) => {
        const count = counts[key] ?? 0;
        const exact = (count * 1000) / total;
        return { key, count, exact, floor: Math.floor(exact), remainder: exact - Math.floor(exact) };
    });
    const visible = raw.filter((row) => row.count > 0);
    if (visible.length === 0) {
        return new Map();
    }
    let assigned = visible.reduce((sum, row) => sum + row.floor, 0);
    let slots = 1000 - assigned;
    const order = [...visible].sort(
        (a, b) => b.remainder - a.remainder || b.count - a.count || a.key.localeCompare(b.key),
    );
    for (let i = 0; slots > 0 && order.length > 0; i++, slots--) {
        order[i % order.length].floor += 1;
    }
    return new Map(visible.map((row) => [row.key, row.floor]));
}

export function formatStatusShare(counts: PlacementCounts, total: number, status: string): string {
    const count = counts[status] ?? 0;
    const rates = displayRatesByStatus(counts, total);
    return formatShareTenths(rates.get(status) ?? 0, count);
}
