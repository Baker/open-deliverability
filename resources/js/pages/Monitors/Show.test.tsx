import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show from './Show';

const checkedAt = '2026-12-09T21:00:01.000Z';

function page(checks: Parameters<typeof Show>[0]['checks']) {
    return renderToStaticMarkup(
        <Show
            kind="ip"
            monitor={{ id: 1, label: '', address: '170.203.16.123', last_status: 'clean' }}
            checks={checks}
            listings={[]}
        />,
    );
}

describe('last checked', () => {
    it('puts the time on the status and under history', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: checkedAt,
                blocklist: { name: 'Spamhaus ZEN', zone: 'zen.spamhaus.org' },
            },
        ]);
        const when = new Date(checkedAt).toLocaleString();

        expect(html).toContain(`Last checked ${when}`);
        expect(html.match(/Last checked/g)?.length).toBe(2);
        expect(html).toContain('Columns');
        expect(html).toContain('>Zone<');
        expect(html).not.toContain('>Code<');
        expect(html).toContain('role="tooltip"');
        expect(html).toContain('This IP has not been listed.');
    });

    it('fills the monitored address into the delist link', () => {
        const html = page([
            {
                id: 1,
                status: 'listed',
                return_code: '127.0.0.2',
                checked_at: checkedAt,
                blocklist: {
                    name: 'Spamhaus ZEN',
                    zone: 'zen.spamhaus.org',
                    delist_url: 'https://check.spamhaus.org/listed/?searchterm={target}',
                },
            },
        ]);

        expect(html).toContain('href="https://check.spamhaus.org/listed/?searchterm=170.203.16.123"');
        expect(html).toContain('Delist');
    });

    it('leaves the time off when nothing has been checked', () => {
        const html = page([]);

        expect(html).not.toContain('Last checked');
        expect(html).not.toContain('History');
    });

    it('puts a hit ahead of a clean lookup', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: checkedAt,
                blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
            },
            {
                id: 2,
                status: 'listed',
                return_code: '127.0.0.2',
                checked_at: checkedAt,
                blocklist: { name: 'Spamhaus ZEN', zone: 'zen.spamhaus.org' },
            },
        ]);

        expect(html.indexOf('Spamhaus ZEN')).toBeLessThan(html.indexOf('PSBL'));
    });

    it('leaves an unreadable check time off the status', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: 'not-a-date',
                blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
            },
        ]);

        expect(html.match(/Last checked/g)?.length).toBe(1);
        expect(html).not.toContain('role="tooltip"');
    });
});

const longMxHost =
    'mail-relay-hostname-with-many-labels-and-a-very-long-subdomain-name.department.corporate-mail.example.com';

function domainPage(dns_health: NonNullable<Parameters<typeof Show>[0]['dns_health']>) {
    return renderToStaticMarkup(
        <Show
            kind="domain"
            monitor={{ id: 2, label: 'Mail', domain: 'example.com', last_status: 'unknown' }}
            checks={[]}
            dns_health={dns_health}
        />,
    );
}

describe('dns health', () => {
    it('renders mx ok with stacked mobile cards and desktop table markup', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'ok',
                    records: [{ host: longMxHost, priority: 10 }],
                },
            },
        });

        expect(html).toContain('Mail servers found');
        expect(html).toContain(longMxHost);
        expect(html).toContain('>10<');
        expect(html).toContain('sm:hidden');
        expect(html).toContain('sm:block');
        expect(html).toContain('table-fixed');
    });

    it('explains nodata when both fallback lookups are unknown', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'unchecked' },
                        aaaa: { state: 'unchecked' },
                    },
                },
            },
        });

        expect(html).toContain('check whether this domain has an A or AAAA record');
        expect(html).toContain('tell if senders can deliver mail');
    });

    it('explains nodata with an A-record fallback', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'present', addrs: ['203.0.113.10'] },
                        aaaa: { state: 'absent' },
                    },
                },
            },
        });

        expect(html).toContain('Mail falls back to this domain');
        expect(html).toContain('203.0.113.10');
    });

    it('explains partial fallback when A failed and AAAA is present', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'unchecked' },
                        aaaa: { state: 'present', addrs: ['2001:db8::9'] },
                    },
                },
            },
        });

        expect(html).toContain('Mail may fall back to this domain');
        expect(html).toContain('AAAA record (2001:db8::9)');
        expect(html).toContain('check whether this domain has an A record');
    });

    it('shows invalid null MX badge copy', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'error',
                    reason: 'invalid_null_mx',
                },
            },
        });

        expect(html).toContain('Invalid MX records');
        expect(html).toContain('keep only the null MX with priority 0');
    });

    it('explains nodata when no A or AAAA fallback exists', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'absent' },
                        aaaa: { state: 'absent' },
                    },
                },
            },
        });

        expect(html).toContain('mail can&#x27;t be delivered');
    });

    it('shows unrecognized none copy', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: {
                mx: { status: 'none' },
            },
        });

        expect(html).toContain('No MX records were found. Choose Check now to update this result.');
    });

    it('explains generic mx lookup errors', () => {
        const html = domainPage({
            checked_at: checkedAt,
            checks: { mx: { status: 'error' } },
        });

        expect(html).toContain('check MX records');
    });

    it('shows empty copy before the first check', () => {
        const html = renderToStaticMarkup(
            <Show
                kind="domain"
                monitor={{ id: 2, label: 'Fresh', domain: 'fresh.example', last_status: 'unknown' }}
                checks={[]}
                dns_health={null}
            />,
        );

        expect(html).toContain('No DNS health check yet.');
    });
});
