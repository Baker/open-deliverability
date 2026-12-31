import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show, { DNSHealthSection } from './Show';
import type { DNSHealth } from './dnsHealthDisplay';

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

function domainHealth(overrides: Partial<DNSHealth['checks']> & Pick<DNSHealth['checks'], 'mx'>): DNSHealth {
    return {
        checked_at: checkedAt,
        checks: {
            spf: { status: 'none' },
            dmarc: { status: 'missing' },
            ...overrides,
        },
    };
}

function domainPage(dns_health: DNSHealth | null) {
    return renderToStaticMarkup(
        <Show
            kind="domain"
            monitor={{ id: 2, label: 'Mail', domain: 'example.com', last_status: 'unknown' }}
            checks={[]}
            dns_health={dns_health}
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

describe('dns health', () => {
    it('renders mx ok with stacked mobile cards and desktop table markup', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'ok',
                    records: [{ host: longMxHost, priority: 10 }],
                },
            }),
        );

        expect(html).toContain('Mail servers found');
        expect(html).toContain(longMxHost);
        expect(html).toContain('>10<');
        expect(html).toContain('sm:hidden');
        expect(html).toContain('sm:block');
        expect(html).toContain('table-fixed');
        expect(html).toContain('Sender policy (SPF)');
    });

    it('explains nodata when both fallback lookups are unknown', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'unchecked' },
                        aaaa: { state: 'unchecked' },
                    },
                },
            }),
        );

        expect(html).toContain('check whether this domain has an A or AAAA record');
        expect(html).toContain('tell if senders can deliver mail');
    });

    it('explains nodata with an A-record fallback', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'present', addrs: ['203.0.113.10'] },
                        aaaa: { state: 'absent' },
                    },
                },
            }),
        );

        expect(html).toContain('Mail falls back to this domain');
        expect(html).toContain('203.0.113.10');
    });

    it('explains partial fallback when A failed and AAAA is present', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'unchecked' },
                        aaaa: { state: 'present', addrs: ['2001:db8::9'] },
                    },
                },
            }),
        );

        expect(html).toContain('Mail may fall back to this domain');
        expect(html).toContain('AAAA record (2001:db8::9)');
        expect(html).toContain('check whether this domain has an A record');
    });

    it('shows invalid null MX badge copy with cause first', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'error',
                    reason: 'invalid_null_mx',
                },
            }),
        );

        expect(html).toContain('Invalid MX records');
        expect(html).toContain('A null MX must use priority 0 and be the only MX record.');
        expect(html).toContain('keep only the null MX with priority 0');
    });

    it('shows mixed null MX cause before fix line', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'error',
                    reason: 'mixed_null_mx',
                },
            }),
        );

        expect(html).toContain('A null MX record is mixed with regular MX records.');
    });

    it('explains nodata when no A or AAAA fallback exists', () => {
        const html = domainPage(
            domainHealth({
                mx: {
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'absent' },
                        aaaa: { state: 'absent' },
                    },
                },
            }),
        );

        expect(html).toContain('mail can&#x27;t be delivered');
    });

    it('shows unrecognized dns copy for unknown mx status', () => {
        const html = domainPage(
            domainHealth({
                mx: { status: 'weird' },
            }),
        );

        expect(html).toContain('This DNS check result isn&#x27;t recognized. Choose Check now to update it.');
    });

    it('explains generic mx lookup errors', () => {
        const html = domainPage(
            domainHealth({
                mx: { status: 'error' },
            }),
        );

        expect(html).toContain('check MX records');
    });

    it('shows DMARC unchecked when legacy checks omit it', () => {
        const html = domainPage(
            domainHealth({
                mx: { status: 'ok', records: [{ host: 'mx.example.com', priority: 10 }] },
                spf: { status: 'ok', record: 'v=spf1 -all' },
                dmarc: { status: 'unchecked' },
            }),
        );
        expect(html).toContain('SPF record found');
        expect(html).toContain('DMARC policy');
        expect(html).toContain('Not checked yet');
    });

    it('renders spf permerror and plus_all warning badges', () => {
        const html = domainPage(
            domainHealth({
                mx: { status: 'ok', records: [{ host: 'mx.example.com', priority: 10 }] },
                spf: {
                    status: 'ok',
                    record: 'v=spf1 +all',
                    warnings: ['plus_all'],
                },
            }),
        );

        expect(html).toContain('Allows any sender (+all)');
        expect(html).toContain('v=spf1 +all');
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

        expect(html).toContain('The first check runs within 30 minutes, or choose Check now.');
    });

    it('shows loading copy while dns health is pending', () => {
        const emptyLoading = renderToStaticMarkup(<DNSHealthSection dnsHealth={null} loading />);
        expect(emptyLoading).toContain('Running DNS health checks');

        const updating = renderToStaticMarkup(
            <DNSHealthSection
                dnsHealth={domainHealth({ mx: { status: 'ok', records: [] }, spf: { status: 'none' } })}
                loading
            />,
        );
        expect(updating).toContain('Updating DNS health');
    });

    it('shows checked time in the dns health header', () => {
        const html = domainPage(
            domainHealth({
                mx: { status: 'ok', records: [{ host: 'mx.example.com', priority: 10 }] },
                spf: { status: 'ok', record: 'v=spf1 -all' },
            }),
        );
        expect(html).toContain('Checked');
        expect(html).toContain('Sender policy (SPF)');
    });

    it('shows stale label when dns health is stale', () => {
        const html = domainPage({
            checked_at: '2020-01-01T00:00:00.000Z',
            stale: true,
            checks: {
                mx: { status: 'none', reason: 'nodata' },
                spf: { status: 'none' },
            },
        });

        expect(html).toContain('Stale');
    });
});

const longPtr = 'mail-relay-hostname-with-many-labels.example.com';

function ipReversePage(reverse_dns: NonNullable<Parameters<typeof Show>[0]['reverse_dns']>) {
    return renderToStaticMarkup(
        <Show
            kind="ip"
            monitor={{ id: 3, label: 'edge', address: '203.0.113.10', last_status: 'unknown' }}
            checks={[]}
            reverse_dns={reverse_dns}
        />,
    );
}

describe('reverse dns', () => {
    it('shows empty copy before the first check', () => {
        const html = renderToStaticMarkup(
            <Show
                kind="ip"
                monitor={{ id: 3, label: 'edge', address: '203.0.113.10', last_status: 'unknown' }}
                checks={[]}
                reverse_dns={null}
            />,
        );

        expect(html).toContain('No reverse DNS check yet.');
    });

    it('renders forward confirmed with stacked mobile ptr cards', () => {
        const html = ipReversePage({
            checked_at: checkedAt,
            status: 'forward_confirmed',
            label: 'Reverse DNS confirmed',
            detail: longPtr,
            confirmed: longPtr,
            names: [longPtr, 'alt.example.com'],
            ptr_lines: [
                { name: longPtr, detail: 'Forward lookup matches this IP.' },
                { name: 'alt.example.com', detail: 'Forward lookup does not match this IP.' },
            ],
        });

        expect(html).toContain('Reverse DNS confirmed');
        expect(html).toContain(longPtr);
        expect(html).toContain('sm:hidden');
    });

    it('renders missing, mismatch, error, skipped, and partial labels', () => {
        const missing = ipReversePage({
            checked_at: checkedAt,
            status: 'missing',
            label: 'No reverse DNS (PTR) record',
            detail: 'No PTR record was published for this address.',
        });
        expect(missing).toContain('No reverse DNS (PTR) record');

        const mismatch = ipReversePage({
            checked_at: checkedAt,
            status: 'mismatch',
            label: 'Reverse DNS does not match this IP',
            detail: 'PTR points to mail.example.com, which resolves to 203.0.113.99, not 203.0.113.10',
        });
        expect(mismatch).toContain('Reverse DNS does not match this IP');

        const error = ipReversePage({
            checked_at: checkedAt,
            status: 'error',
            label: "Couldn't check reverse DNS",
            detail: 'DNS lookup timed out',
        });
        expect(error).toContain('Couldn&#x27;t check reverse DNS');

        const skipped = ipReversePage({
            checked_at: checkedAt,
            status: 'skipped',
            label: 'Not checked: not a public sending IP',
            detail: 'This is a private address. Monitor the public IP your mail actually leaves from.',
        });
        expect(skipped).toContain('Not checked: not a public sending IP');

        const partial = ipReversePage({
            checked_at: checkedAt,
            status: 'partial_no_match',
            label: 'No match in the first 10 PTR names',
            detail: 'Only the first 10 PTR names were checked, and none resolves back to this IP.',
            partial_summary: '1 more name was not checked.',
            partial_unchecked_hint: 'The names under "We did not check" might still match this IP.',
            partial_unchecked_names: ['b.example.com'],
            truncated: true,
        });
        expect(partial).toContain('No match in the first 10 PTR names');
        expect(partial).toContain('We did not check');
        expect(partial).toContain('b.example.com');
        expect(partial).toContain('might still match this IP');
        expect(partial).toContain('1 more name was not checked.');
        expect(partial).not.toContain('Check again after removing unused PTR records');
        expect(partial).not.toContain('none resolves back to this IP. 1 more');
    });
});
