import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkBlocklistsPanel } from './LinkBlocklists';

describe('LinkBlocklistsPanel S4 seed layout', () => {
    it('renders ZEN PBL policy notes without a delist action', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: '203.0.113.10',
                            status: 'clean',
                            policy_notes: [
                                {
                                    list_name: 'Spamhaus ZEN',
                                    message:
                                        "Policy list (residential or dynamic IP), not a spam listing. This doesn't affect links.",
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('Policy list (residential or dynamic IP)');
        expect(html).not.toContain('Delist');
    });

    it('shows refused-or-blocked scan issues and broader list badges', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: '203.0.113.77',
                            status: 'listed_broader',
                        },
                        {
                            host: 'refused.example',
                            status: 'incomplete',
                            issues: [{ list_name: 'Spamhaus DBL', category: 'Query refused or blocked' }],
                            next_steps: [
                                'The DNS resolver refused this list query. Public resolvers are often blocked.',
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('Listed on broader lists');
        expect(html).toContain('Query refused or blocked');
        expect(html).toContain('Public resolvers are often blocked');
        expect(html).toContain('whitespace-nowrap');
    });

    it('omits delist links when the URL template is missing', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'listed.example',
                            status: 'listed',
                            listings: [
                                {
                                    list_name: 'URIBL',
                                    zone: 'multi.uribl.com',
                                    return_code: '127.0.0.2',
                                    delist_url: '',
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('URIBL');
        expect(html).not.toContain('Delist');
    });

    it('keeps long hostname badges and host columns on one line', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'very-long-tracking.sub-domain.example.co.uk',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com', return_code: '127.0.0.2' }],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('data-host-label="domain"');
        expect(html).toContain('w-max max-w-[28rem]');
        expect(html).toContain('min-w-[10rem]');
        expect(html).toContain('whitespace-nowrap');
    });
});
