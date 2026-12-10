import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Blocklists from './Blocklists';

const quiet = {
    id: 1,
    name: 'Spamhaus ZEN',
    zone: 'zen.spamhaus.org',
    kind: 'ip',
    enabled: true,
    query_zone: '',
    delist_url: '',
    queries: 10,
    errors: 1,
    average_ms: 20,
};

function page(overrides: Partial<typeof quiet>, extra: Partial<typeof quiet> = {}) {
    return renderToStaticMarkup(
        <Blocklists
            ips={[{ ...quiet, ...overrides }]}
            domains={[
                {
                    id: 2,
                    name: 'Spamhaus DBL',
                    zone: 'dbl.spamhaus.org',
                    kind: 'domain',
                    enabled: false,
                    query_zone: '',
                    delist_url: '',
                    queries: 0,
                    errors: 0,
                    average_ms: 0,
                    ...extra,
                },
            ]}
            problems={[]}
        />,
    );
}

describe('block list admin', () => {
    it('asks before disabling or enabling a list', () => {
        const html = page({});

        expect(html).toContain('Disable Spamhaus ZEN?');
        expect(html).toContain('zen.spamhaus.org is left out of the next check for every account.');
        expect(html).toContain('Enable Spamhaus DBL?');
        expect(html).toContain('dbl.spamhaus.org is included in the next check for every account.');
        expect(html).toContain('value="false"');
        expect(html).toContain('value="true"');
    });

    it('puts enabled problem lists first and sorts the rest by name', () => {
        const row = (name: string, errors: number, enabled: boolean) => ({
            id: name.length,
            name,
            zone: `${name}.example`,
            kind: 'ip',
            enabled,
            query_zone: '',
            delist_url: '',
            queries: 10,
            errors,
            average_ms: 1,
        });
        const html = renderToStaticMarkup(
            <Blocklists
                ips={[
                    row('Middle', 0, true),
                    row('Zebra', 9, true),
                    row('Alpha', 4, true),
                    row('Aaron', 10, false),
                    row('Beta', 10, false),
                ]}
                domains={[]}
                problems={[]}
            />,
        );
        const order = ['Alpha', 'Zebra', 'Aaron', 'Beta', 'Middle'].map((name) => html.indexOf(`>${name}<`));
        expect(order.every((index) => index >= 0)).toBe(true);
        expect([...order].sort((a, b) => a - b)).toEqual(order);
    });

    it('colors a zone by its error rate', () => {
        expect(page({ errors: 6 }).includes('font-medium text-red-700')).toBe(true);
        expect(page({ errors: 3 }).includes('font-medium text-amber-700')).toBe(true);
        expect(page({ errors: 2 }).includes('font-medium text-red-700')).toBe(false);
        expect(page({ errors: 2 }).includes('font-medium text-amber-700')).toBe(false);
        expect(page({ queries: 0, errors: 0 }).includes('font-medium text-red-700')).toBe(false);
    });

    it('shows a query zone and a delist URL when the list has them', () => {
        const html = page({
            query_zone: 'paid.zen.example',
            delist_url: 'https://check.spamhaus.org/listed/?searchterm={target}',
        });

        expect(html).toContain('Queried as paid.zen.example');
        expect(html).toContain('https://check.spamhaus.org/listed/?searchterm={target}');
        expect(html).toContain('Add this block list?');
        expect(html).toContain('Edit Spamhaus ZEN?');
        expect(html).toContain('Remove Spamhaus ZEN?');
    });
});
