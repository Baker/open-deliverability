import { describe, expect, it } from 'vitest';

import {
    displayBuckets,
    displayGmailTabBreakdown,
    formatShareTenths,
    placementDashboardText,
    shareForMainBucket,
    sumDisplayTenths,
} from './placementDisplay';

describe('placementDisplay', () => {
    it('uses one displayBuckets path for dashboard and panel main buckets', () => {
        const counts = { inbox: 1, missing: 1, error: 1 };
        const total = 3;
        const rows = displayBuckets(counts, total);
        for (const row of rows) {
            expect(shareForMainBucket(counts, total, row.key)).toBe(formatShareTenths(row.rateTenths, row.count));
        }
        expect(shareForMainBucket(counts, 3, 'inbox')).toBe('33.4%');
        expect(shareForMainBucket(counts, 3, 'missing')).toBe('33.3%');
        expect(shareForMainBucket(counts, 3, 'error')).toBe('33.3%');
        expect(placementDashboardText(counts, 3)).toBe('1 inbox (33.4%), 1 missing (33.3%), 1 error (33.3%)');
    });

    it('sums display tenths to 100.0% for inbox plus Gmail tab folders', () => {
        const counts = { inbox: 1, promotions: 1, social: 1 };
        expect(sumDisplayTenths(counts, 3)).toBe(1000);
    });

    it('assigns the extra tenth to Gmail tabs with integer remainders', () => {
        const counts = { inbox: 51, promotions: 18, social: 25, pending: 10 };
        const tabs = displayBuckets(counts, 104).find((row) => row.key === 'gmail_tabs');
        expect(tabs && formatShareTenths(tabs.rateTenths, tabs.count)).toBe('41.4%');
        const pending = displayBuckets(counts, 104).find((row) => row.key === 'pending');
        expect(pending && formatShareTenths(pending.rateTenths, pending.count)).toBe('9.6%');
    });

    it('keeps inbox + Gmail tabs shares at 100% with tab breakdown inside tabs', () => {
        const counts = { inbox: 1, promotions: 1, social: 1 };
        expect(sumDisplayTenths(counts, 3)).toBe(1000);
        expect(shareForMainBucket(counts, 3, 'inbox')).toBe('33.3%');
        expect(shareForMainBucket(counts, 3, 'gmail_tabs')).toBe('66.7%');
        const tabsRow = displayBuckets(counts, 3).find((row) => row.key === 'gmail_tabs');
        const breakdown = displayGmailTabBreakdown(counts, 3);
        expect(breakdown.reduce((sum, row) => sum + row.rateTenths, 0)).toBe(tabsRow?.rateTenths);
    });

    it('nested tab shares sum exactly to the Gmail tabs total (not 42.9 vs 42.8)', () => {
        const counts = { inbox: 2, promotions: 1, social: 1, updates: 1, spam: 2 };
        const total = 7;
        const tabsRow = displayBuckets(counts, total).find((row) => row.key === 'gmail_tabs');
        expect(tabsRow && formatShareTenths(tabsRow.rateTenths, tabsRow.count)).toBe('42.8%');
        const breakdown = displayGmailTabBreakdown(counts, total);
        const nestedSum = breakdown.reduce((sum, row) => sum + row.rateTenths, 0);
        expect(nestedSum).toBe(tabsRow?.rateTenths);
        expect(nestedSum).toBe(428);
        const roundedPerRowOnTotal = (['promotions', 'social', 'updates'] as const).reduce(
            (sum, key) => sum + Math.round(((counts[key] ?? 0) / total) * 1000),
            0,
        );
        expect(roundedPerRowOnTotal).toBe(429);
    });

    it('orders dashboard buckets and sums display rates to 100%', () => {
        const counts = { inbox: 4, promotions: 2, spam: 2, missing: 1, error: 1 };
        expect(sumDisplayTenths(counts, 10)).toBe(1000);
        expect(placementDashboardText(counts, 10)).toBe(
            '4 inbox (40%), 2 Gmail tabs (20%), 2 spam (20%), 1 missing (10%), 1 error (10%)',
        );
    });

    it('shows <0.1% for a tiny nonzero share', () => {
        const rows = displayBuckets({ inbox: 1, spam: 9999 }, 10000);
        const spam = rows.find((row) => row.key === 'spam');
        expect(spam && formatShareTenths(spam.rateTenths, spam.count)).toBe('100%');
        const inbox = rows.find((row) => row.key === 'inbox');
        expect(inbox && formatShareTenths(inbox.rateTenths, inbox.count)).toBe('<0.1%');
    });

    it('shows 0% when the count is zero', () => {
        expect(formatShareTenths(0, 0)).toBe('0%');
    });
});
