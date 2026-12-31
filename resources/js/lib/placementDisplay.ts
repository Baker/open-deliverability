export type PlacementCounts = Record<string, number>;

const gmailTabKeys = ['promotions', 'social', 'updates'] as const;

const mainBucketOrder = ['inbox', 'gmail_tabs', 'spam', 'missing', 'pending', 'error', 'unrecognized'] as const;

/** Main buckets for every screen; ties break in this order (inbox first). */
export const dashboardBucketDefs = [
    { key: 'inbox', label: 'inbox', dashboardLabel: 'inbox' },
    { key: 'gmail_tabs', label: 'Gmail tabs', dashboardLabel: 'Gmail tabs', aggregate: gmailTabKeys },
    { key: 'spam', label: 'spam', dashboardLabel: 'spam' },
    { key: 'missing', label: 'missing', dashboardLabel: 'missing' },
    { key: 'pending', label: 'pending', dashboardLabel: 'pending' },
    { key: 'error', label: 'error', dashboardLabel: 'error' },
    {
        key: 'unrecognized',
        label: 'Other or unrecognized status',
        dashboardLabel: 'Other or unrecognized status',
    },
] as const;

export type DisplayBucket = {
    key: string;
    label: string;
    dashboardLabel: string;
    count: number;
    rateTenths: number;
};

export function providerLabel(provider: string): string {
    if (provider === 'gmail') return 'Gmail';
    if (provider === 'outlook') return 'Outlook';
    if (provider === 'imap') return 'Other mailboxes (IMAP)';
    return provider;
}

export function gmailTabsCount(counts: PlacementCounts): number {
    return gmailTabKeys.reduce((sum, key) => sum + (counts[key] ?? 0), 0);
}

export function bucketCount(counts: PlacementCounts, key: string, aggregate?: readonly string[]): number {
    if (aggregate) {
        return aggregate.reduce((sum, part) => sum + (counts[part] ?? 0), 0);
    }
    return counts[key] ?? 0;
}

type LRMRow = {
    key: string;
    count: number;
    floor: number;
    remainder: number;
};

/** Largest-remainder using integer remainders (count×budget mod totalCount). */
export function distributeTenthsAmong(
    buckets: { key: string; count: number }[],
    totalCount: number,
    tenthsBudget: number,
    canonicalOrder: readonly string[],
): Map<string, number> {
    if (totalCount <= 0 || tenthsBudget <= 0) {
        return new Map();
    }
    const raw: LRMRow[] = buckets
        .filter((bucket) => bucket.count > 0)
        .map((bucket) => {
            const numerator = bucket.count * tenthsBudget;
            return {
                key: bucket.key,
                count: bucket.count,
                floor: Math.floor(numerator / totalCount),
                remainder: numerator % totalCount,
            };
        });
    if (raw.length === 0) {
        return new Map();
    }
    let slots = tenthsBudget - raw.reduce((sum, row) => sum + row.floor, 0);
    const order = [...raw].sort((a, b) => {
        if (b.remainder !== a.remainder) {
            return b.remainder - a.remainder;
        }
        return canonicalOrder.indexOf(a.key) - canonicalOrder.indexOf(b.key);
    });
    for (let i = 0; slots > 0; i++, slots--) {
        order[i % order.length].floor += 1;
    }
    return new Map(raw.map((row) => [row.key, row.floor]));
}

/** Main-row shares: budget 1000 tenths (=100.0%). */
export function distributeRateTenths(
    buckets: { key: string; count: number }[],
    total: number,
    canonicalOrder: readonly string[],
): Map<string, number> {
    return distributeTenthsAmong(buckets, total, 1000, canonicalOrder);
}

export function displayBuckets(counts: PlacementCounts, total: number, defs = dashboardBucketDefs): DisplayBucket[] {
    if (total <= 0) {
        return [];
    }
    const buckets = defs.map((def) => ({
        key: def.key,
        count: bucketCount(counts, def.key, 'aggregate' in def ? def.aggregate : undefined),
    }));
    const rates = distributeRateTenths(buckets, total, mainBucketOrder);
    return defs
        .map((def) => {
            const count = bucketCount(counts, def.key, 'aggregate' in def ? def.aggregate : undefined);
            return {
                key: def.key,
                label: def.label,
                dashboardLabel: def.dashboardLabel,
                count,
                rateTenths: rates.get(def.key) ?? 0,
            };
        })
        .filter((row) => row.count > 0);
}

/** Tab-folder rows: split the main Gmail-tabs tenths across promotions/social/updates. */
export function displayGmailTabBreakdown(
    counts: PlacementCounts,
    placementTotal: number,
): { key: string; count: number; rateTenths: number }[] {
    const tabsTotal = gmailTabsCount(counts);
    if (tabsTotal <= 0 || placementTotal <= 0) {
        return [];
    }
    const tabsRow = displayBuckets(counts, placementTotal).find((row) => row.key === 'gmail_tabs');
    const tabsBudget = tabsRow?.rateTenths ?? 0;
    const buckets = gmailTabKeys.map((key) => ({ key, count: counts[key] ?? 0 }));
    const rates = distributeTenthsAmong(buckets, tabsTotal, tabsBudget, gmailTabKeys);
    return gmailTabKeys
        .filter((key) => (counts[key] ?? 0) > 0)
        .map((key) => ({
            key,
            count: counts[key] ?? 0,
            rateTenths: rates.get(key) ?? 0,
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
        .map((row) => `${row.count} ${row.dashboardLabel} (${formatShareTenths(row.rateTenths, row.count)})`)
        .join(', ');
}

export function sumDisplayTenths(counts: PlacementCounts, total: number, defs = dashboardBucketDefs): number {
    return displayBuckets(counts, total, defs).reduce((sum, row) => sum + row.rateTenths, 0);
}

export function shareForMainBucket(counts: PlacementCounts, total: number, key: string): string {
    const row = displayBuckets(counts, total).find((bucket) => bucket.key === key);
    const count = bucketCount(counts, key, key === 'gmail_tabs' ? gmailTabKeys : undefined);
    return formatShareTenths(row?.rateTenths ?? 0, count);
}
