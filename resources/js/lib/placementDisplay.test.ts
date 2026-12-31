import { describe, expect, it } from 'vitest';

import {
    displayBuckets,
    displayRatesByStatus,
    formatShareTenths,
    formatStatusShare,
    placementDashboardText,
    sumDisplayTenths,
} from './placementDisplay';

describe('placementDisplay', () => {
    it('orders dashboard buckets and sums display rates to 100%', () => {
        const counts = { inbox: 4, promotions: 2, spam: 2, missing: 1, error: 1 };
        expect(sumDisplayTenths(counts, 10)).toBe(1000);
        expect(placementDashboardText(counts, 10)).toBe(
            '4 inbox (40%), 2 tabs (20%), 2 spam (20%), 1 missing (10%), 1 error (10%)',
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

    it('aggregates gmail tab folders into tabs', () => {
        const counts = { inbox: 1, promotions: 1, social: 1, updates: 1 };
        const text = placementDashboardText(counts, 4);
        expect(text).toContain('3 tabs (75%)');
        expect(text).toContain('1 inbox (25%)');
    });

    it('rounds three equal buckets to 33.4/33.3/33.3', () => {
        const counts = { inbox: 1, spam: 1, missing: 1 };
        const rates = displayRatesByStatus(counts, 3);
        expect(formatStatusShare(counts, 3, 'inbox')).toBe('33.4%');
        expect(formatStatusShare(counts, 3, 'spam')).toBe('33.3%');
        expect(formatStatusShare(counts, 3, 'missing')).toBe('33.3%');
        expect([...rates.values()].reduce((sum, tenths) => sum + tenths, 0)).toBe(1000);
    });
});
