import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show from './Show';

const emptySummary = { total: 0, provisional: false, counts: {} };

describe('Seeds Show auth alignment', () => {
    it('renders SPF/DKIM alignment detail used beside sending IP diagnostics', () => {
        const html = renderToStaticMarkup(
            <Show
                test={{
                    id: 9,
                    subject: 'Auth fixture',
                    from_address: 'sender@example.com',
                    message_id: '<a@example.com>',
                    status: 'complete',
                    received_at: '2026-01-02T12:00:00Z',
                    text_preview: null,
                    headers: null,
                    authentication_results: { spf: { result: 'pass' }, dmarc: { result: 'pass' } },
                }}
                placements={[]}
                placement_summary={{ overall: emptySummary, by_provider: {} }}
                auth_alignment={{
                    from_domain: 'example.com',
                    from_domain_unicode: 'exämple.com',
                    comparison_basis: 'Default comparison (relaxed)',
                    spf_alignment_mode: 'strict',
                    dkim_alignment_mode: 'unknown',
                    spf: {
                        result: 'softfail',
                        domain: 'mail.example.com',
                        authenticated: false,
                        aligned: 'not_aligned',
                        why: 'different org',
                    },
                    dkim: [
                        {
                            domain: 'example.com',
                            selector: 's1',
                            valid: false,
                            valid_known: true,
                            failed: true,
                            error: 'body hash mismatch',
                            aligned: 'unknown',
                            domain_from_header: true,
                            selector_from_header: true,
                        },
                    ],
                    authenticated_alignment: { spf: true, dkim: true },
                }}
                link_hosts={{ recorded: false }}
                link_blocklists={{ recorded: false }}
                sending_ip={{ recorded: false }}
            />,
        );
        expect(html).toContain('SPF and DKIM alignment');
        expect(html).toContain('Not aligned — different org');
        expect(html).toContain('Signature failed');
        expect(html).toContain('body hash mismatch');
        expect(html).toContain('SPF passes and aligns');
    });

    it('explains SPF matches that still fail authentication', () => {
        const html = renderToStaticMarkup(
            <Show
                test={{
                    id: 10,
                    subject: 'SPF neutral',
                    from_address: 'sender@example.com',
                    message_id: '<b@example.com>',
                    status: 'complete',
                    received_at: '2026-01-02T12:00:00Z',
                    text_preview: null,
                    headers: null,
                    authentication_results: null,
                }}
                placements={[]}
                placement_summary={{ overall: emptySummary, by_provider: {} }}
                auth_alignment={{
                    from_domain: 'example.com',
                    comparison_basis: 'Default comparison (relaxed)',
                    spf_alignment_mode: 'relaxed',
                    dkim_alignment_mode: 'relaxed',
                    spf: { result: 'neutral', domain: 'example.com', authenticated: false, aligned: 'aligned' },
                    dkim: [],
                }}
                link_hosts={{ recorded: false }}
                link_blocklists={{ recorded: false }}
                sending_ip={{ recorded: false }}
            />,
        );
        expect(html).toContain('Domain matches, but SPF neutral');
    });
});
