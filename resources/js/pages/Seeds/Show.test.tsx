import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show from './Show';

const baseSummary = {
    total: 1,
    provisional: false,
    counts: { inbox: 1 },
    rates: { inbox: 100 },
};

describe('Seeds Show', () => {
    it('renders sending IP, link blocklists, and auth context for a complete test', () => {
        const html = renderToStaticMarkup(
            <Show
                test={{
                    id: 1,
                    subject: 'S5 fixture',
                    from_address: 'sender@example.com',
                    message_id: '<msg@example.com>',
                    status: 'complete',
                    received_at: '2026-01-02T12:00:00Z',
                    text_preview: 'Hello seed body',
                    headers: { Subject: ['S5 fixture'] },
                    authentication_results: {
                        spf: { result: 'pass' },
                        dkim: { valid: true },
                        dmarc: { result: 'pass' },
                    },
                }}
                placements={[
                    {
                        id: 2,
                        provider: 'Example',
                        address: 'seed@inbox.example',
                        status: 'inbox',
                        folder: 'INBOX',
                        headers: { 'X-Test': ['1'] },
                        metadata: {
                            size: 1200,
                            flags: ['\\Seen'],
                            internal_date: '2026-01-02T12:01:00Z',
                        },
                        checked_at: '2026-01-02T12:01:00Z',
                    },
                ]}
                placement_summary={{
                    overall: baseSummary,
                    by_provider: { Example: baseSummary },
                }}
                auth_alignment={{
                    from_domain: 'example.com',
                    from_domain_unicode: 'example.com',
                    comparison_basis: 'Default comparison (relaxed)',
                    spf_alignment_mode: 'relaxed',
                    dkim_alignment_mode: 'relaxed',
                    auth_dmarc_display: 'pass',
                    spf: { result: 'pass', domain: 'example.com', authenticated: true, aligned: 'aligned' },
                    dkim: [
                        {
                            domain: 'example.com',
                            selector: 's1',
                            valid: true,
                            valid_known: true,
                            failed: false,
                            aligned: 'aligned',
                        },
                    ],
                }}
                link_hosts={{
                    recorded: true,
                    omitted: 2,
                    hosts: [
                        { host: 'example.com', count: 1, is_ip: false, same_org_as_from: true },
                        { host: '203.0.113.9', count: 1, is_ip: true, same_org_as_from: false },
                    ],
                }}
                link_blocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'track.example.com',
                            status: 'listed',
                            listings: [
                                {
                                    list_name: 'URIBL',
                                    zone: 'multi.uribl.com',
                                    return_code: '127.0.0.2',
                                    meaning: 'blacklist',
                                    delist_url: 'https://delist.example/{target}',
                                },
                            ],
                        },
                    ],
                }}
                sending_ip={{
                    recorded: true,
                    address: '93.184.216.34',
                    family: 'ipv4',
                    fcrdns: {
                        state: 'ready',
                        status: 'forward_confirmed',
                        label: 'Reverse DNS confirmed',
                        detail: 'Confirmed PTR.',
                        confirmed: 'mail.example.com',
                        checked_at: '2026-01-02T11:00:00Z',
                    },
                }}
            />,
        );
        expect(html).toContain('S5 fixture');
        expect(html).toContain('Reverse DNS confirmed');
        expect(html).toContain('Confirmed PTR.');
        expect(html).toContain('Listed on a blocklist');
        expect(html).toContain('Delist');
        expect(html).toContain('SPF and DKIM alignment');
        expect(html).toContain('Hello seed body');
        expect(html).toContain('Headers');
        expect(html).toContain('Showing 2 link hosts');
        expect(html).toContain('2 more unique hosts');
    });

    it('hides the test status badge for provisional complete tests', () => {
        const html = renderToStaticMarkup(
            <Show
                test={{
                    id: 3,
                    subject: 'Provisional',
                    from_address: 'sender@example.com',
                    message_id: '<p@example.com>',
                    status: 'complete',
                    received_at: '2026-01-02T12:00:00Z',
                    text_preview: null,
                    headers: null,
                    authentication_results: null,
                }}
                placements={[]}
                placement_summary={{
                    overall: { total: 0, provisional: true, counts: {} },
                    by_provider: {},
                }}
                auth_alignment={{
                    from_domain: '',
                    comparison_basis: 'Default comparison (relaxed)',
                    spf_alignment_mode: 'relaxed',
                    dkim_alignment_mode: 'relaxed',
                    spf: { result: 'none', domain: '', authenticated: false, aligned: 'unknown' },
                    dkim: [],
                }}
                link_hosts={{ recorded: false }}
                link_blocklists={{ recorded: false }}
                sending_ip={{ recorded: false }}
            />,
        );
        expect(html).toContain('Provisional');
        expect(html).not.toContain('data-status="complete"');
    });
});
