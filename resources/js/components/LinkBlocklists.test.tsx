import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkBlocklistsPanel } from './LinkBlocklists';

describe('LinkBlocklistsPanel', () => {
    it('covers recorded states', () => {
        const notRecorded = renderToStaticMarkup(<LinkBlocklistsPanel linkBlocklists={{ recorded: false }} />);
        expect(notRecorded).toContain('not recorded');
        expect(notRecorded).toContain('Send a new test');

        const pending = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [], reload_hint: true }} />,
        );
        expect(pending).toContain('Checking extracted link hosts');
        expect(pending).toContain('updates automatically');
        expect(pending).not.toContain('Reload');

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
                            next_steps: ['Clean on 2 lists.'],
                        },
                        {
                            host: 'part.example',
                            status: 'incomplete',
                            next_steps: [
                                'This host may still be listed. Send a new test to check again.',
                                'Clean on 1 list.',
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(stacked).toContain('sm:hidden');
        expect(stacked).toContain('Timed out');
        expect(stacked).toContain('Clean on 1 list');
    });

    it('renders pending stale and error host rollups', () => {
        const stale = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'pending_stale',
                    reload_hint: true,
                    section_next_steps: ['Send a new test to check link blocklists again.'],
                    hosts: [],
                }}
            />,
        );
        expect(stale).toContain('did not finish');

        const incomplete = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'mix.example',
                            status: 'incomplete',
                            issues: [{ list_name: 'URIBL', category: 'Query refused or blocked' }],
                            next_steps: [
                                'This host may still be listed. Send a new test to check again.',
                                'The DNS resolver refused this list query. Public resolvers are often blocked.',
                            ],
                        },
                        {
                            host: 'down.example',
                            status: 'error',
                            issues: [{ list_name: 'Spamhaus DBL', category: 'Lookup failed' }],
                        },
                    ],
                }}
            />,
        );
        expect(incomplete).toContain('Incomplete scan');
        expect(incomplete).toContain('Scan error');
        expect(incomplete).toContain('Public resolvers are often blocked');
    });

    it('renders pending host status labels on ready scans', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [{ host: 'waiting.example', status: 'pending' }],
                }}
            />,
        );
        expect(html).toContain('Scan pending');
    });

    it('renders pending_stale host status as scan error', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [{ host: 'stale-host.example', status: 'pending_stale' }],
                }}
            />,
        );
        expect(html).toContain('Scan error');
    });

    it('renders duplicate meaning and code without doubling', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'dup-meaning.example',
                            status: 'listed',
                            listings: [
                                {
                                    list_name: 'URIBL',
                                    zone: 'multi.uribl.com',
                                    return_code: '127.0.0.2',
                                    meaning: '127.0.0.2',
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('127.0.0.2');
        expect(html).not.toContain('— 127.0.0.2 (127.0.0.2)');
    });

    it('stacks listings policy notes and issues for one host', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'stacked.example',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com', return_code: '127.0.0.2' }],
                            policy_notes: [{ list_name: 'ZEN', message: 'Policy note.' }],
                            issues: [{ list_name: 'DBL', category: 'Timed out' }],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('Policy note.');
        expect(html).toContain('Timed out');
        expect(html).toContain('127.0.0.2');
    });

    it('renders listings without meaning or return codes', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'bare-listing.example',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com' }],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('URIBL');
        expect(html).not.toContain('—');
    });

    it('renders code-only listing lines', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'code-only.example',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com', return_code: '127.0.0.2' }],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('(127.0.0.2)');
    });

    it('renders meaning-only listing lines', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'meaning.example',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com', meaning: 'blacklist' }],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('— blacklist');
        expect(html).not.toContain('(blacklist)');
    });

    it('renders listing codes and scope hints', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'u.example',
                            status: 'listed',
                            listings: [
                                {
                                    list_name: 'UCEPROTECT Level 2',
                                    zone: 'dnsbl-2.uceprotect.net',
                                    return_code: '127.0.0.2',
                                    meaning: '127.0.0.2',
                                    scope_hint:
                                        'Broader network listing; treat as lower confidence than a single-IP list.',
                                    lookup_target: 'org.example',
                                },
                                {
                                    list_name: 'ZEN',
                                    zone: 'zen.spamhaus.org',
                                    return_code: '127.0.0.99',
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('Via registrable domain org.example');
        expect(html).toContain('127.0.0.99');
        expect(html).toContain('lower confidence');
    });

    it('renders ZEN PBL policy notes without Delist', () => {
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
                            next_steps: ['Clean on 1 list.'],
                        },
                    ],
                }}
            />,
        );
        expect(html).not.toContain('Listed on a blocklist');
        expect(html).toContain('Policy list (residential or dynamic IP)');
        expect(html).not.toContain('Delist');
        expect(html).toContain('Clean on 1 list.');
    });

    it('keeps listed-bad.example host sizing and status badge on one line', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'listed-bad.example',
                            status: 'listed',
                            listings: [{ list_name: 'URIBL', zone: 'multi.uribl.com', return_code: '127.0.0.2' }],
                        },
                        {
                            host: 'very-long-tracking.sub-domain.example.co.uk',
                            status: 'listed',
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('listed-');
        expect(html).toContain('bad.');
        expect(html).toContain('example');
        expect(html).toContain('data-host-label="domain"');
        expect(html).toContain('w-max max-w-[28rem]');
        expect(html).toContain('min-w-[10rem]');
        expect(html).toContain('whitespace-nowrap');
        expect(html).not.toContain('<wbr');
        expect(html).toContain('listed-bad.example');
    });

    it('renders pending scans without reload normally', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [] }} />,
        );
        expect(html).toContain('updates automatically');
    });

    it('renders IPv6 hosts on one line and unknown status labels', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        { host: '2001:db8::53', status: 'custom_status' },
                        {
                            host: 'listed.example',
                            status: 'listed',
                            listings: [
                                {
                                    list_name: 'ZEN',
                                    zone: 'zen.spamhaus.org',
                                    meaning: 'blocked',
                                    return_code: 'blocked',
                                },
                            ],
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('2001:db8::53');
        expect(html).toContain('custom_status');
        expect(html).toContain('blocked');
    });

    it('renders policy notes without a list name and empty listing cells', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        {
                            host: 'clean.example',
                            status: 'clean',
                            policy_notes: [{ list_name: '', message: 'Policy note only.' }],
                        },
                        { host: 'bare.example', status: 'listed_broader' },
                    ],
                }}
            />,
        );
        expect(html).toContain('Policy note only.');
        expect(html).toContain('No listings');
    });

    it('keeps IPv4 hosts on one line in the desktop table', () => {
        const html = renderToStaticMarkup(
            <LinkBlocklistsPanel
                linkBlocklists={{
                    recorded: true,
                    state: 'ready',
                    hosts: [
                        { host: '203.0.113.77', status: 'listed_broader' },
                        { host: 'very-long-tracking.sub-domain.example.co.uk', status: 'clean' },
                    ],
                }}
            />,
        );
        expect(html).toContain('203.0.113.77');
        expect(html).toContain('whitespace-nowrap');
        expect(html).not.toContain('<wbr');
        expect(html).not.toMatch(/break-all/);
        expect(html).toContain('data-host-label="domain"');
    });
});
