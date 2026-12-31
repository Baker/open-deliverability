import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import {
    DmarcCheckBlock,
    MxCheckBlock,
    SpfChain,
    SpfCheckBlock,
    type DNSHealthSPFNode,
    dmarcBadgeLabel,
    dmarcBadgeTone,
    dmarcExplanation,
    dmarcUnrecognized,
    dnsHealthLastGoodStale,
    mxBadgeTone,
    mxExplanation,
    spfBadgeLabel,
    spfBadgeTone,
    spfExplanation,
    spfUnrecognized,
} from './dnsHealthDisplay';

describe('dns health display blocks', () => {
    it('covers spf permerror, warnings, chain, and last-good error states', () => {
        const perm = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'permerror',
                    reason: 'too_many_void_lookups',
                    record: 'v=spf1 include:broken.example -all',
                }}
            />,
        );
        expect(perm).toContain('void lookups');

        const nested = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'ok',
                    record: 'v=spf1 include:child.example -all',
                    lookup_count: 2,
                    warnings: ['no_all', 'question_all'],
                    chain: {
                        domain: 'example.com',
                        record: 'v=spf1 include:child.example -all',
                        lookup_contribution: 2,
                        children: [
                            {
                                domain: 'child.example',
                                record: 'v=spf1 -all',
                                lookup_contribution: 1,
                                error: 'syntax',
                            },
                        ],
                    },
                }}
            />,
        );
        expect(nested).toContain('child.example');
        expect(nested).toContain('Problem at this hop in the include chain');

        const lastGood = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'error',
                    last_good_at: '2026-01-01T00:00:00Z',
                    last_good: {
                        status: 'ok',
                        record: 'v=spf1 -all',
                    },
                }}
            />,
        );
        expect(lastGood).toContain('Last successful check');
        expect(lastGood).toContain('v=spf1 -all');
    });

    it('covers mx null-mx and dual A/AAAA fallback copy', () => {
        expect(mxExplanation({ status: 'null_mx' })).toContain('accepts no mail');
        expect(
            mxExplanation({
                status: 'none',
                reason: 'nodata',
                fallback: {
                    a: { state: 'present', addrs: ['192.0.2.1'] },
                    aaaa: { state: 'present', addrs: ['2001:db8::1'] },
                },
            }),
        ).toContain('AAAA record');
    });

    it('covers mx last-good and mixed null MX copy', () => {
        const mx = renderToStaticMarkup(
            <MxCheckBlock
                mx={{
                    status: 'error',
                    last_good_at: '2026-01-01T00:00:00Z',
                    last_good: {
                        status: 'ok',
                        records: [{ host: 'mx.example.com', priority: 10 }],
                    },
                }}
            />,
        );
        expect(mx).toContain('Last successful check');
        expect(mx).toContain('mx.example.com');

        const mixed = renderToStaticMarkup(
            <MxCheckBlock
                mx={{
                    status: 'error',
                    reason: 'mixed_null_mx',
                }}
            />,
        );
        expect(mixed).toContain('mixed with regular MX');
        expect(mixed).toContain('amber');

        const invalidNull = renderToStaticMarkup(<MxCheckBlock mx={{ status: 'error', reason: 'invalid_null_mx' }} />);
        expect(invalidNull).toContain('null MX must use priority 0');
    });

    it('covers spf redirect loop hop copy in chain', () => {
        const html = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'permerror',
                    reason: 'redirect_loop',
                    chain: {
                        domain: 'a.example',
                        children: [
                            {
                                domain: 'b.example',
                                included_from: 'a.example',
                                children: [
                                    {
                                        domain: 'a.example',
                                        included_from: 'b.example',
                                        error: 'redirect_loop',
                                    },
                                ],
                            },
                        ],
                    },
                }}
            />,
        );
        expect(html).toContain('SPF redirect loop');
        expect(html).toContain('b.example redirects back to a.example');
        expect(html).toContain('redirect=');
        expect(html).not.toContain('Remove that include');
        expect(
            spfExplanation({
                status: 'permerror',
                reason: 'redirect_loop',
                chain: {
                    domain: 'a.example',
                    children: [
                        {
                            domain: 'a.example',
                            included_from: 'b.example',
                            error: 'redirect_loop',
                        },
                    ],
                },
            }),
        ).toContain('redirect=');
    });

    it('covers spf redirect loop fallbacks and hop without included_from', () => {
        expect(spfExplanation({ status: 'permerror', reason: 'redirect_loop' })).toContain('redirect chain loops');
        const html = renderToStaticMarkup(
            <SpfChain
                chain={{
                    domain: 'solo.example',
                    children: [{ domain: 'solo.example', error: 'redirect_loop' }],
                }}
            />,
        );
        expect(html).not.toContain('Problem at this hop in the include chain');
        expect(
            spfExplanation({
                status: 'permerror',
                reason: 'redirect_loop',
                chain: {
                    domain: 'x.example',
                    children: [{ domain: 'x.example', error: 'redirect_loop' }],
                },
            }),
        ).toContain('creates the cycle');
    });

    it('covers spf include loop hop copy in chain', () => {
        const html = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'permerror',
                    reason: 'include_loop',
                    chain: {
                        domain: 'parent.example',
                        children: [
                            {
                                domain: 'loop.example',
                                included_from: 'parent.example',
                                error: 'include_loop',
                            },
                        ],
                    },
                }}
            />,
        );
        expect(html).toContain('parent.example includes loop.example');
    });

    it('covers mx unrecognized badge without duplicated detail', () => {
        const html = renderToStaticMarkup(<MxCheckBlock mx={{ status: 'weird_mx' }} />);
        expect(html).toContain('isn&#x27;t recognized');
        expect(html.match(/isn&#x27;t recognized/g)?.length).toBe(1);
        expect(mxExplanation({ status: 'weird_mx' })).toBeNull();
    });

    it('covers remaining spf badge and explanation variants', () => {
        for (const [reason, label] of [
            ['multiple_spf', 'More than one SPF record'],
            ['syntax', 'SPF syntax error'],
            ['too_many_lookups', 'Too many DNS lookups'],
        ] as const) {
            const html = renderToStaticMarkup(
                <SpfCheckBlock spf={{ status: 'permerror', reason, record: 'v=spf1 -all' }} />,
            );
            expect(html).toContain(label);
        }

        const none = renderToStaticMarkup(<SpfCheckBlock spf={{ status: 'none' }} />);
        expect(none).toContain('No SPF record');
        expect(none).toContain('Publish a TXT record');

        const question = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 ?all', warnings: ['question_all'] }} />,
        );
        expect(question).toContain('Permissive ?all');
        expect(question).toContain('unusually permissive');

        const unknown = renderToStaticMarkup(<SpfCheckBlock spf={{ status: 'mystery' }} />);
        expect(unknown).toContain('isn&#x27;t recognized');

        const err = renderToStaticMarkup(<SpfCheckBlock spf={{ status: 'error' }} />);
        expect(err).toContain('Couldn&#x27;t check SPF. DNS lookup failed');

        const lookups = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 ~all', lookup_count: 4 }} />,
        );
        expect(lookups).toContain('uses 4 of 10 allowed DNS lookups');
    });

    it('covers mx nxdomain, aaaa-only fallback, and spf warning lines', () => {
        const nx = renderToStaticMarkup(<MxCheckBlock mx={{ status: 'none', reason: 'nxdomain' }} />);
        expect(nx).toContain('doesn&#x27;t exist in DNS');

        const aaaaOnly = renderToStaticMarkup(
            <MxCheckBlock
                mx={{
                    status: 'none',
                    reason: 'nodata',
                    fallback: {
                        a: { state: 'absent' },
                        aaaa: { state: 'present', addrs: ['2001:db8::1'] },
                    },
                }}
            />,
        );
        expect(aaaaOnly).toContain('AAAA record');

        const plus = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 +all', warnings: ['plus_all'] }} />,
        );
        expect(plus).toContain('+all lets any server');

        const noAll = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 ip4:203.0.113.0/24', warnings: ['no_all'] }} />,
        );
        expect(noAll).toContain('neutral');

        const permUnknown = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'permerror', reason: 'future_reason', record: 'v=spf1 -all' }} />,
        );
        expect(permUnknown).toContain('isn&#x27;t recognized');
        expect(permUnknown.match(/isn&#x27;t recognized/g)?.length).toBe(1);
    });

    it('covers void permerror copy and badge tone helpers', () => {
        const voidHtml = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{ status: 'permerror', reason: 'too_many_void_lookups', lookup_count: 3, void_count: 3 }}
            />,
        );
        expect(voidHtml).toContain('3 void DNS lookup');
        expect(voidHtml).not.toContain('uses 3 of 10');

        expect(spfBadgeTone({ status: 'permerror', reason: 'syntax' })).toBe('permerror');
        expect(spfBadgeTone({ status: 'ok', warnings: ['question_all'] })).toBe('warning');
        expect(spfExplanation({ status: 'permerror', reason: 'weird_future' })).toBeNull();

        const genericSyntax = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'permerror', reason: 'syntax', record: 'v=spf1 |broken| -all' }} />,
        );
        expect(genericSyntax).toContain('Fix unknown mechanisms');

        const mystery = renderToStaticMarkup(<SpfCheckBlock spf={{ status: 'mystery', record: 'v=spf1 -all' }} />);
        expect(mystery).toContain('isn&#x27;t recognized');
        expect(mystery.match(/isn&#x27;t recognized/g)?.length).toBe(1);

        const unchecked = renderToStaticMarkup(<SpfCheckBlock spf={{ status: 'unchecked' }} />);
        expect(unchecked).toContain('Not checked yet');

        const recordOnly = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 ip4:203.0.113.1 -all', lookup_count: 1 }} />,
        );
        expect(recordOnly).toContain('Record');
        expect(recordOnly).toContain('203.0.113.1');

        expect(mxBadgeTone({ status: 'error', reason: 'invalid_null_mx' })).toBe('permerror');
        expect(spfExplanation({ status: 'ok', record: 'v=spf1 ip4:1.2.3.4', warnings: ['no_all'] })).toContain(
            'neutral',
        );

        expect(spfBadgeLabel({ status: 'permerror', reason: 'too_many_void_lookups' })).toBe(
            'Too many void DNS lookups',
        );
        expect(spfUnrecognized({ status: 'permerror', reason: 'too_many_void_lookups' })).toBe(false);

        const twoLookups = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'ok',
                    lookup_count: 2,
                    chain: {
                        domain: 'root.example',
                        record: 'v=spf1 include:child.example -all',
                        cumulative_lookups: 2,
                        children: [
                            {
                                domain: 'child.example',
                                record: 'v=spf1 -all',
                                lookup_contribution: 1,
                                cumulative_lookups: 2,
                            },
                        ],
                    },
                }}
            />,
        );
        expect(twoLookups).toContain('1 lookup (total 2)');
        expect(twoLookups).toContain('Each step shows its own lookups and the running total.');

        const plainSpf = renderToStaticMarkup(
            <SpfCheckBlock spf={{ status: 'ok', record: 'v=spf1 -all', lookup_count: 0 }} />,
        );
        expect(plainSpf).not.toContain('Each step shows its own lookups');

        let deepChain: DNSHealthSPFNode = { domain: 'root' };
        let node = deepChain;
        for (let i = 0; i < 4; i++) {
            const child: DNSHealthSPFNode = { domain: `hop${i}.example` };
            node.children = [child];
            node = child;
        }
        const nested = renderToStaticMarkup(<SpfChain chain={deepChain} />);
        expect(nested).toContain('pl-1.5');
        expect(nested).toContain('sm:pl-9');

        expect(
            spfExplanation({
                status: 'ok',
                lookup_count: 2,
                chain: { domain: 'macro.example', children: [{ domain: '%{d}', macro_unevaluated: true }] },
            }),
        ).toContain('macro term not counted');

        for (const [reason, label] of [
            ['include_no_spf', 'Included domain has no SPF'],
            ['include_loop', 'SPF include loop'],
            ['redirect_loop', 'SPF redirect loop'],
            ['too_many_mx_names', 'Too many MX hostnames'],
        ] as const) {
            expect(spfBadgeLabel({ status: 'permerror', reason })).toBe(label);
        }

        expect(spfExplanation({ status: 'permerror', reason: 'include_no_spf' })).toContain(
            'An included domain has no SPF',
        );
        expect(
            spfExplanation({
                status: 'permerror',
                reason: 'include_no_spf',
                chain: {
                    domain: 'root.example',
                    children: [
                        {
                            domain: 'nosp.example',
                            included_from: 'root.example',
                            error: 'include_no_spf',
                        },
                    ],
                },
            }),
        ).toContain('Fix or remove that include');

        expect(
            renderToStaticMarkup(
                <SpfCheckBlock
                    spf={{
                        status: 'ok',
                        records: ['v=spf1 -all', 'v=spf1 include:other.example -all'],
                        reason: 'multiple_spf',
                    }}
                />,
            ),
        ).toContain('v=spf1 include:other.example');

        expect(
            renderToStaticMarkup(
                <SpfCheckBlock
                    spf={{
                        status: 'ok',
                        chain: {
                            domain: 'macro.example',
                            children: [{ domain: '%{d}._spf.example', macro_unevaluated: true }],
                        },
                    }}
                />,
            ),
        ).toContain('Not evaluated without a sender IP');

        expect(dnsHealthLastGoodStale('2020-01-01T00:00:00Z')).toBe(true);
        expect(dnsHealthLastGoodStale(undefined)).toBe(false);
        expect(spfExplanation({ status: 'permerror', reason: 'too_many_mx_names', lookup_count: 2 })).toContain(
            '10 mail hosts',
        );
        expect(
            spfExplanation({
                status: 'permerror',
                reason: 'include_loop',
                chain: {
                    domain: 'loop.example',
                    children: [{ domain: 'loop.example', included_from: 'parent.example', error: 'include_loop' }],
                },
            }),
        ).toContain('parent.example includes loop.example');
        expect(
            spfExplanation({ status: 'ok', warnings: ['redirect_ignored'], record: 'v=spf1 -all redirect=x' }),
        ).toContain('ignore the redirect');
        expect(mxExplanation({ status: 'weird' })).toBeNull();

        const exceeds = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'permerror',
                    reason: 'too_many_lookups',
                    lookup_count: 11,
                    chain: {
                        domain: 'root.example',
                        exceeds_lookup_limit: true,
                        children: [
                            {
                                domain: 'child.example',
                                lookup_contribution: 1,
                                cumulative_lookups: 11,
                                exceeds_lookup_limit: true,
                            },
                        ],
                    },
                }}
            />,
        );
        expect(exceeds).toContain('total 11');
        expect(exceeds).toContain('over the limit');

        const staleLastGood = renderToStaticMarkup(
            <SpfCheckBlock
                spf={{
                    status: 'error',
                    last_good_at: '2020-01-01T00:00:00Z',
                    last_good: { status: 'ok', record: 'v=spf1 -all' },
                }}
            />,
        );
        expect(staleLastGood).toContain('Stale');

        expect(
            spfExplanation({ status: 'ok', lookup_count: 3, void_count: 1, record: 'v=spf1 include:x.example -all' }),
        ).toContain('void lookup');

        expect(
            renderToStaticMarkup(
                <SpfCheckBlock
                    spf={{
                        status: 'ok',
                        chain: {
                            domain: 'root.example',
                            children: [
                                {
                                    domain: 'missing.example',
                                    void: true,
                                    lookup_contribution: 1,
                                    cumulative_lookups: 1,
                                },
                            ],
                        },
                    }}
                />,
            ),
        ).toContain('Void lookup');

        expect(
            renderToStaticMarkup(
                <SpfCheckBlock
                    spf={{
                        status: 'permerror',
                        reason: 'include_no_spf',
                        chain: {
                            domain: 'root.example',
                            children: [
                                { domain: 'nosp.example', included_from: 'root.example', error: 'include_no_spf' },
                            ],
                        },
                    }}
                />,
            ),
        ).toContain('included from root.example');
    });

    it('covers dmarc states, org fallback, and warnings', () => {
        const reject = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    record: 'v=DMARC1; p=reject; rua=mailto:dmarc@example.com',
                    parsed: { p: 'reject', pct: 100, adkim: 'r', aspf: 'r', rua: ['mailto:dmarc@example.com'] },
                }}
            />,
        );
        expect(reject).toContain('DMARC policy');
        expect(reject).toContain('Receivers reject mail that fails DMARC.');
        expect(reject).toContain('Policy');
        expect(reject).toContain('v=DMARC1');
        expect(reject).toContain('p=reject');
        expect(reject).toMatch(/once|Record/);

        const none = renderToStaticMarkup(<DmarcCheckBlock dmarc={{ status: 'none', record: 'v=DMARC1; p=none' }} />);
        expect(none).toContain('monitor only');

        const missing = renderToStaticMarkup(<DmarcCheckBlock dmarc={{ status: 'missing' }} />);
        expect(missing).toContain('No DMARC record');
        expect(missing).toContain('amber');

        const org = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    lookup_source: 'organizational',
                    lookup_host: 'example.com',
                    record: 'v=DMARC1; p=reject',
                    parsed: { p: 'reject', pct: 100, adkim: 'r', aspf: 'r' },
                }}
            />,
        );
        expect(org).toContain('organizational domain');
        expect((org.match(/organizational domain/g) ?? []).length).toBe(1);

        const warn = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    warnings: ['partial_pct', 'weak_subdomain_policy'],
                    record: 'v=DMARC1; p=reject; sp=none; pct=25',
                    parsed: { p: 'reject', sp: 'none', pct: 25, adkim: 'r', aspf: 'r' },
                }}
            />,
        );
        expect(warn).toContain('pct is below 100');
        expect(dmarcBadgeTone({ status: 'missing' })).toBe('warning');
        expect(dmarcExplanation({ status: 'error', reason: 'timeout' })).toContain('timed out');

        expect(dmarcExplanation({ status: 'unchecked' })).toContain('not been checked');
        expect(dmarcExplanation({ status: 'error', reason: 'dns_failure' })).toContain('lookup failed');
        expect(dmarcExplanation({ status: 'error' })).toContain("Couldn't check DMARC");
        expect(dmarcExplanation({ status: 'mystery' })).toContain("isn't recognized");
        expect(dmarcExplanation({ status: 'invalid', reason: 'missing_p' })).toContain('p=none');
        expect(dmarcExplanation({ status: 'invalid', reason: 'duplicate_p' })).toContain('only one p=');
        expect(dmarcExplanation({ status: 'invalid', reason: 'duplicate_tag' })).toContain('at most once');
        expect(dmarcExplanation({ status: 'invalid', reason: 'malformed' })).toContain('v=DMARC1');
        expect(dmarcExplanation({ status: 'invalid', reason: 'unknown_syntax' })).toContain('valid DMARC');
        expect(
            dmarcExplanation({
                status: 'ok',
                parsed: { p: 'reject', pct: 100, adkim: 'r', aspf: 'r' },
                warnings: ['partial_pct'],
            }),
        ).toContain('pct is below 100');

        const lastGood = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'error',
                    reason: 'timeout',
                    last_good_at: '2020-01-01T00:00:00Z',
                    last_good: {
                        status: 'ok',
                        record: 'v=DMARC1; p=quarantine',
                        parsed: { p: 'quarantine', pct: 100, adkim: 'r', aspf: 'r' },
                    },
                }}
            />,
        );
        expect(lastGood).toContain('Last successful check');
        expect(lastGood).toContain('Stale');
        expect(lastGood).toContain('p=quarantine');
        expect((lastGood.match(/p=quarantine/g) ?? []).length).toBe(1);

        const noRua = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    record: 'v=DMARC1; p=reject',
                    parsed: { p: 'reject', pct: 100, adkim: 'r', aspf: 'r' },
                }}
            />,
        );
        expect(noRua).toContain('No aggregate report address');

        expect(dmarcBadgeLabel({ status: 'invalid', reason: 'bad_pct' })).toBe('Invalid pct value');
        expect(dmarcUnrecognized({ status: 'invalid', reason: 'future_reason' })).toBe(true);
        expect(dmarcExplanation({ status: 'multiple', record_count: 1 })).toContain('There is 1 DMARC record');
        const multi = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'multiple',
                    record_count: 2,
                    records: ['v=DMARC1; p=none', 'v=DMARC1; p=reject'],
                    record: 'v=DMARC1; p=none',
                }}
            />,
        );
        expect(multi).toContain('2 DMARC records');
        expect(multi).toContain('Record 1');
        expect(multi).toContain('Record 2');

        const orgSpNone = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'subdomain_not_enforced',
                    lookup_source: 'organizational',
                    lookup_host: 'example.co.uk',
                    record: 'v=DMARC1; p=reject; sp=none',
                    parsed: {
                        p: 'reject',
                        sp: 'none',
                        effective_p: 'none',
                        effective_from: 'sp',
                        applies_to_subdomain: true,
                        pct: 100,
                        pct_default: true,
                        adkim: 'r',
                        adkim_default: true,
                        aspf: 'r',
                        aspf_default: true,
                    },
                }}
            />,
        );
        expect(orgSpNone).toContain('Not enforced for this subdomain');
        expect(orgSpNone).toContain('reject (organizational domain)');
        expect(orgSpNone).toContain('none (monitor only), applies to this subdomain');
        expect(orgSpNone).toContain('100 (default)');
        expect(orgSpNone).not.toContain('weaker than the organizational policy');
        expect(orgSpNone).not.toContain('for this subdomain)');
        expect(
            dmarcExplanation({
                status: 'subdomain_not_enforced',
                lookup_host: 'example.co.uk',
                parsed: { p: 'reject', sp: 'none', pct: 100, adkim: 'r', aspf: 'r' },
                warnings: ['weak_subdomain_policy'],
            }),
        ).toContain("sets sp=none, so receivers don't block spoofed mail");
        expect(
            dmarcExplanation({
                status: 'subdomain_not_enforced',
                lookup_host: 'example.co.uk',
                parsed: { p: 'reject', sp: 'none', pct: 100, adkim: 'r', aspf: 'r' },
            }),
        ).toContain('To protect it, set sp=quarantine or sp=reject on example.co.uk');
        expect(
            dmarcExplanation({
                status: 'subdomain_not_enforced',
                lookup_host: 'example.co.uk',
                parsed: {
                    p: 'reject',
                    sp: 'none',
                    effective_from: 'sp',
                    pct: 100,
                    adkim: 'r',
                    aspf: 'r',
                },
            }),
        ).toContain("sets sp=none, so receivers don't block spoofed mail");
        expect(
            dmarcExplanation({
                status: 'subdomain_not_enforced',
                lookup_host: 'noneorg.example',
                parsed: {
                    p: 'none',
                    sp_default: true,
                    effective_from: 'p',
                    pct: 100,
                    adkim: 'r',
                    aspf: 'r',
                },
            }),
        ).toContain('The organizational record has no sp, so p=none applies to this subdomain');

        const orgSpQuarantine = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    lookup_source: 'organizational',
                    lookup_host: 'quar.test',
                    record: 'v=DMARC1; p=reject; sp=quarantine',
                    parsed: {
                        p: 'reject',
                        sp: 'quarantine',
                        effective_p: 'quarantine',
                        effective_from: 'sp',
                        applies_to_subdomain: true,
                        pct: 100,
                        pct_default: true,
                        adkim: 'r',
                        adkim_default: true,
                        aspf: 'r',
                        aspf_default: true,
                    },
                }}
            />,
        );
        expect(orgSpQuarantine).toContain('reject (organizational domain)');
        expect(orgSpQuarantine).toContain('quarantine (send spoofed mail to spam), applies to this subdomain');

        const orgSpInheritsP = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    lookup_source: 'organizational',
                    lookup_host: 'dmarc.test',
                    record: 'v=DMARC1; p=reject',
                    parsed: {
                        p: 'reject',
                        sp_default: true,
                        effective_p: 'reject',
                        effective_from: 'p',
                        applies_to_subdomain: true,
                        pct: 100,
                        pct_default: true,
                        adkim: 'r',
                        adkim_default: true,
                        aspf: 'r',
                        aspf_default: true,
                    },
                }}
            />,
        );
        expect(orgSpInheritsP).toContain('reject (organizational domain)');
        expect(orgSpInheritsP).toContain('not set (subdomains use p=reject), applies to this subdomain');

        expect(
            dmarcExplanation({
                status: 'none',
                parsed: { p: 'none', p_implicit: true, pct: 100, adkim: 'r', aspf: 'r' },
            }),
        ).toContain('No policy tag');

        const explicitAlign = renderToStaticMarkup(
            <DmarcCheckBlock
                dmarc={{
                    status: 'ok',
                    record: 'v=DMARC1; p=none; adkim=r; aspf=r',
                    parsed: {
                        p: 'none',
                        pct: 100,
                        adkim: 'r',
                        adkim_default: false,
                        aspf: 'r',
                        aspf_default: false,
                    },
                }}
            />,
        );
        expect(explicitAlign).toContain('relaxed');
        expect(explicitAlign).not.toContain('(default)');

        expect(renderToStaticMarkup(<DmarcCheckBlock dmarc={{ status: 'missing' }} />)).toContain('No DMARC record');

        expect(dmarcExplanation({ status: 'unchecked' })).toContain('not been checked');
        expect(
            dmarcExplanation({
                status: 'ok',
                parsed: { p: 'reject', pct: 50, adkim: 'r', aspf: 'r' },
                warnings: ['partial_pct'],
            }),
        ).toContain('pct');
        expect(
            renderToStaticMarkup(
                <DmarcCheckBlock
                    dmarc={{
                        status: 'ok',
                        record: 'v=DMARC1; p=reject',
                        parsed: {
                            p: 'reject',
                            pct: 100,
                            sp_default: true,
                            pct_default: true,
                            adkim: 's',
                            aspf: 's',
                        },
                    }}
                />,
            ),
        ).toContain('100 (default)');

        expect(dmarcBadgeTone({ status: 'invalid' })).toBe('permerror');
        expect(dmarcBadgeTone({ status: 'multiple' })).toBe('permerror');
        expect(dmarcBadgeTone({ status: 'ok', warnings: ['partial_pct'] })).toBe('warning');
        expect(dmarcBadgeTone({ status: 'error' })).toBe('error');
        expect(dmarcExplanation({ status: 'invalid', reason: 'missing_p' })).toContain('p=none');
        expect(dmarcExplanation({ status: 'invalid', reason: 'malformed' })).toContain('semicolons');
        expect(dmarcExplanation({ status: 'error', reason: 'timeout' })).toContain('timed out');
        expect(dmarcExplanation({ status: 'error' })).toContain("Couldn't check DMARC");
        expect(dmarcExplanation({ status: 'none', warnings: ['weak_subdomain_policy'] })).toContain('subdomain');
        expect(
            dmarcExplanation({
                status: 'ok',
                parsed: { p: 'quarantine', pct: 100, adkim: 'r', aspf: 'r' },
            }),
        ).toContain('Receivers send mail that fails DMARC to spam.');
        expect(dmarcExplanation({ status: 'invalid', reason: 'bad_pct' })).toContain('RFC 7489');
        expect(
            dmarcExplanation({
                status: 'ok',
                parsed: { p: 'reject', pct: 100, adkim: 'r', aspf: 'r' },
            }),
        ).toBe('Receivers reject mail that fails DMARC.');
    });
});
