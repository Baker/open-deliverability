import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Blocklists, { listMatches } from './Blocklists';

const quiet = {
    id: 1,
    name: 'Spamhaus ZEN',
    zone: 'zen.spamhaus.org',
    kind: 'ipv4',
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
            ipv4={[{ ...quiet, ...overrides }]}
            ipv6={[]}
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
            kind: 'ipv4',
            enabled,
            query_zone: '',
            delist_url: '',
            queries: 10,
            errors,
            average_ms: 1,
        });
        const html = renderToStaticMarkup(
            <Blocklists
                ipv4={[
                    row('Middle', 0, true),
                    row('Zebra', 9, true),
                    row('Alpha', 4, true),
                    row('Aaron', 10, false),
                    row('Beta', 10, false),
                ]}
                ipv6={[]}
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

    it('shows a query zone and keeps the delist URL in the edit form', () => {
        const html = page({
            query_zone: 'paid.zen.example',
            delist_url: 'https://check.spamhaus.org/listed/?searchterm={target}',
        });

        expect(html).toContain('Queried as paid.zen.example');
        expect(html).toContain('value="https://check.spamhaus.org/listed/?searchterm={target}"');
        expect(html).not.toContain('<p class="truncate text-sm text-stone-500">');
        expect(html).toContain('Add a list');
        expect(html).toContain('value="ipv4"');
        expect(html).toContain('value="ipv6"');
        expect(html).toContain('IPv6 lists');
        expect(html).toContain('Edit Spamhaus ZEN?');
        expect(html).toContain('Remove Spamhaus ZEN?');
        expect(html).toContain('aria-label="Edit"');
        expect(html).toContain('aria-label="Remove"');
        expect(html).toContain('aria-label="Disable"');
        expect(html).toContain('aria-label="Enable"');
        expect(html).toContain('aria-label="Filter lists"');
        expect(html).toContain('Failing');
    });

    it('matches a list by name, zone, and status', () => {
        const zen = { ...quiet, query_zone: 'paid.zen.example', errors: 6 };
        const dbl = {
            ...quiet,
            id: 2,
            name: 'Spamhaus DBL',
            zone: 'dbl.spamhaus.org',
            kind: 'domain',
            enabled: false,
            query_zone: '',
            errors: 0,
        };

        expect(listMatches(zen, 'SPAM', 'all')).toBe(true);
        expect(listMatches(zen, 'paid.zen', 'all')).toBe(true);
        expect(listMatches(zen, 'dbl', 'all')).toBe(false);
        expect(listMatches(dbl, '', 'disabled')).toBe(true);
        expect(listMatches(zen, '', 'disabled')).toBe(false);
        expect(listMatches(zen, '', 'failing')).toBe(true);
        expect(listMatches({ ...zen, enabled: false }, '', 'failing')).toBe(false);
        expect(listMatches(zen, 'spam', 'enabled')).toBe(true);
        expect(listMatches(dbl, 'spam', 'enabled')).toBe(false);
    });
});
