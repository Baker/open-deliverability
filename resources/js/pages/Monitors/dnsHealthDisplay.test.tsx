import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { MxCheckBlock, SpfCheckBlock } from './dnsHealthDisplay';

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
        expect(nested).toContain('lookup here');
        expect(nested).toContain('Problem at this hop');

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
    });
});
