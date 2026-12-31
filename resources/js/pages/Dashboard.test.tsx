import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Dashboard from './Dashboard';

const counts = { ips: 0, domains: 0, listed_ips: 0, listed_domains: 0 };

function markup(checks: Parameters<typeof Dashboard>[0]['checks']) {
    return renderToStaticMarkup(<Dashboard counts={counts} listed={[]} checks={checks} tests={[]} />);
}

describe('recent checks', () => {
    it('shows the address, when it was scanned, the hit count, the result, and a link', () => {
        const checkedAt = '2026-12-09T21:00:01.000Z';
        const html = markup([
            {
                target: '203.0.113.10',
                href: '/monitored-ips/2',
                listed: 0,
                total: 4,
                status: 'clean',
                checked_at: checkedAt,
            },
            {
                target: 'news.example.com',
                href: '/monitored-domains/4',
                listed: 2,
                total: 3,
                status: 'listed',
                checked_at: checkedAt,
            },
        ]);

        expect(html).toContain('href="/monitored-ips/2"');
        expect(html).toContain('203.0.113.10');
        expect(html).toMatch(/ago|yesterday/);
        expect(html).not.toContain(new Date(checkedAt).toLocaleString());
        expect(html).toContain('0/4');
        expect(html).toContain('clean');
        expect(html).toContain('href="/monitored-domains/4"');
        expect(html).toContain('news.example.com');
        expect(html).toContain('2/3');
        expect(html).toContain('listed');
    });

    it('says there are no checks yet when nothing has been scanned', () => {
        expect(markup([])).toContain('No blocklist checks yet.');
    });

    it('names a scan whose address is missing', () => {
        const html = markup([
            {
                target: '',
                href: '/monitored-ips/9',
                listed: 1,
                total: 4,
                status: 'error',
                checked_at: '2026-12-09T21:00:01.000Z',
            },
        ]);

        expect(html).toContain('Monitor');
        expect(html).toContain('1/4');
        expect(html).toContain('error');
        expect(html).toContain('href="/monitored-ips/9"');
    });

    it('shows which monitors are listed and that a lookup error is not a hit', () => {
        const html = renderToStaticMarkup(
            <Dashboard
                counts={{ ips: 2, domains: 1, listed_ips: 1, listed_domains: 0 }}
                listed={[{ kind: 'ip', id: 1, label: 'mail', target: '203.0.113.10' }]}
                checks={[]}
                tests={[
                    {
                        id: 3,
                        subject: 'Launch',
                        from_address: 'news@example.com',
                        status: 'open',
                        received_at: '',
                        placements_count: 3,
                        placements: { spam: 1, inbox: 2 },
                        placement_summary: {
                            total: 3,
                            provisional: false,
                            counts: { inbox: 2, spam: 1 },
                            rates: { inbox: (2 / 3) * 100, spam: (1 / 3) * 100 },
                        },
                    },
                ]}
            />,
        );

        expect(html).toContain('Mail');
        expect(html).toContain('>IP<');
        expect(html).toContain('1 listed.');
        expect(html).toContain('None listed.');
        expect(html).toContain('text-red-700');
        expect(html).toContain('A lookup error is not a hit.');
        expect(html).toContain('2 inbox (66.7%)');
        expect(html).toContain('1 spam (33.3%)');
        expect(html).toContain('href="/seed-tests/3"');
        expect(html).toContain('sm:flex-row');
    });

    it('uses Gmail tabs on the dashboard placement line', () => {
        const html = renderToStaticMarkup(
            <Dashboard
                counts={counts}
                listed={[]}
                checks={[]}
                tests={[
                    {
                        id: 5,
                        subject: 'Tabs',
                        from_address: 'a@b.c',
                        status: 'complete',
                        received_at: '2026-12-09T21:00:01.000Z',
                        placement_summary: {
                            total: 3,
                            provisional: false,
                            counts: { inbox: 1, promotions: 1, social: 1 },
                        },
                    },
                ]}
            />,
        );
        expect(html).toContain('2 Gmail tabs');
        expect(html).toMatch(/ago|yesterday/);
    });

    it('shows the empty placement message when a test has zero seed results', () => {
        const html = renderToStaticMarkup(
            <Dashboard
                counts={counts}
                listed={[]}
                checks={[]}
                tests={[
                    {
                        id: 9,
                        subject: 'Empty',
                        from_address: 'a@b.c',
                        status: 'complete',
                        received_at: '2026-12-09T21:00:01.000Z',
                        placement_summary: {
                            total: 0,
                            provisional: false,
                            counts: {},
                        },
                    },
                ]}
            />,
        );
        expect(html).toContain('No seed inboxes were checked for this test.');
    });

    it('counts several listings and a seed that has not reported a folder', () => {
        const html = renderToStaticMarkup(
            <Dashboard
                counts={{ ips: 4, domains: 2, listed_ips: 2, listed_domains: 0 }}
                listed={[{ kind: 'cidr', id: 9, label: '', target: '203.0.113.0/24' }]}
                checks={[]}
                tests={[
                    {
                        id: 1,
                        subject: 'One',
                        from_address: 'a@b.c',
                        status: 'open',
                        received_at: '',
                        placements_count: 1,
                    },
                    {
                        id: 2,
                        subject: 'Many',
                        from_address: 'c@d.e',
                        status: 'open',
                        received_at: '',
                        placements_count: 4,
                        placements: {},
                    },
                ]}
            />,
        );

        expect(html).toContain('2 listed.');
        expect(html).toContain('cidr');
        expect(html).toContain('1 seed inbox');
        expect(html).toContain('4 seed inboxes');
    });
});
