import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkBlocklistsPanel } from './LinkBlocklists';

describe('LinkBlocklistsPanel', () => {
    it('covers recorded states', () => {
        const notRecorded = renderToStaticMarkup(<LinkBlocklistsPanel linkBlocklists={{ recorded: false }} />);
        expect(notRecorded).toContain('not recorded');

        const pending = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [], reload_hint: true }} />,
        );
        expect(pending).toContain('Checking extracted link hosts');

        const noLinks = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'no_links', hosts: [] }} />,
        );
        expect(noLinks).toContain('No links to check');

        const notChecked = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: '8.8.8.8',
                            status: 'not_checked',
                            not_checked_message:
                                'No blocklists that apply to this host are enabled. Ask an admin to enable some.',
                        },
                    ],
                }}
            />,
        );
        expect(notChecked).toContain('Not checked');

        const listed = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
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
                                    delist_url: 'https://example.com/delist/{target}',
                                },
                            ],
                            next_steps: [
                                'If you control this link, remove or replace it. For a third-party or click-tracking domain, contact the site owner or your ESP.',
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(listed).toContain('Listed on a blocklist');
        expect(listed).toContain('blacklist');
        expect(listed).toContain('Delist');

        const broader = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [{ host: 'bad.example', status: 'listed_broader' }],
                }}
            />,
        );
        expect(broader).toContain('broader lists');

        const stacked = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'mix.example',
                            status: 'listed',
                            listings: [{ list_name: 'Spamhaus DBL', zone: 'dbl.spamhaus.org', meaning: 'spam domain' }],
                            issues: [{ list_name: 'URIBL', category: 'Timed out' }],
                        },
                        {
                            host: 'clean.example',
                            status: 'clean',
                            next_steps: ['Clean on 3 lists.'],
                        },
                    ],
                }}
            />,
        );
        expect(stacked).toContain('sm:hidden');
        expect(stacked).toContain('Timed out');
        expect(stacked).toContain('Clean on 3 lists');
    });
});
