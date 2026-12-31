import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkBlocklistsPanel } from './LinkBlocklists';

describe('LinkBlocklistsPanel', () => {
    it('covers recorded states', () => {
        const notRecorded = renderToStaticMarkup(<LinkBlocklistsPanel linkBlocklists={{ recorded: false }} />);
        expect(notRecorded).toContain('not recorded');

        const pending = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [] }} />,
        );
        expect(pending).toContain('Checking extracted link hosts');

        const noLinks = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'no_links', hosts: [] }} />,
        );
        expect(noLinks).toContain('No links to check');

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
                                    meaning: 'black',
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(listed).toContain('Listed on a blocklist');
        expect(listed).toContain('black');

        const stacked = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'mix.example',
                            status: 'incomplete',
                            issues: [{ list_name: 'URIBL', category: 'timeout' }],
                        },
                        {
                            host: 'clean.example',
                            status: 'clean',
                        },
                    ],
                }}
            />,
        );
        expect(stacked).toContain('sm:hidden');
        expect(stacked).toContain('timeout');
        expect(stacked).toContain('No listings');
    });
});
