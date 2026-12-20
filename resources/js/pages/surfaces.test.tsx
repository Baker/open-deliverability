import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import SeedInboxes from './Admin/SeedInboxes';
import Login from './Auth/Login';
import Register from './Auth/Register';
import Dashboard from './Dashboard';
import ErrorPage from './Error';
import Groups from './Groups/Index';
import GroupShow from './Groups/Show';
import MonitorDomains from './Monitors/Domains';
import MonitorIPs from './Monitors/IPs';
import MonitorShow from './Monitors/Show';
import SeedList from './Seeds/List';
import SeedIndex from './Seeds/Index';
import SeedShow from './Seeds/Show';
import Status from '../components/Status';
import Welcome from './Welcome';

describe('pages render their main states', () => {
    it('renders the public and account pages', () => {
        expect(renderToStaticMarkup(<Welcome laravelVersion="0.3.0" />)).toContain('Laravel Go 0.3.0');
        expect(renderToStaticMarkup(<Login />)).toContain('Log in');
        expect(renderToStaticMarkup(<Register />)).toContain('Create an account');
        expect(renderToStaticMarkup(<ErrorPage error={{ status: 404, message: 'Not found' }} />)).toContain(
            'Not found',
        );
        expect(renderToStaticMarkup(<Status value="mystery" />)).toContain('mystery');
    });

    it('renders an empty dashboard and one with listings', () => {
        const counts = { ips: 1, domains: 1, listed_ips: 1, listed_domains: 0 };
        const empty = renderToStaticMarkup(<Dashboard counts={counts} listed={[]} checks={[]} tests={[]} />);
        expect(empty).toContain('Nothing is listed.');
        expect(empty).toContain('No seed tests yet.');

        const filled = renderToStaticMarkup(
            <Dashboard
                counts={counts}
                listed={[
                    { kind: 'ip', id: 1, label: 'Mail', target: '203.0.113.10' },
                    { kind: 'domain', id: 2, label: '', target: 'news.example' },
                ]}
                checks={[]}
                tests={[{ id: 3, subject: '', from_address: 'a@b.c', status: 'open', received_at: '' }]}
            />,
        );
        expect(filled).toContain('/monitored-ips/1');
        expect(filled).toContain('/monitored-domains/2');
        expect(filled).toContain('(no subject)');
    });

    it('renders monitors, seed tests, and the seed list', () => {
        const ips = renderToStaticMarkup(
            <MonitorIPs
                ips={{
                    data: [{ id: 1, label: 'kmta shared', address: '203.0.113.10', last_status: 'clean' }],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    total: 1,
                }}
                import={null}
            />,
        );
        expect(ips).toContain('Kmta shared');
        expect(ips).not.toContain('Kmta Shared');
        expect(ips).toContain('203.0.113.10');
        expect(ips).toContain('Remove 203.0.113.10?');
        const domains = renderToStaticMarkup(
            <MonitorDomains
                domains={{
                    data: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    total: 1,
                }}
                import={null}
            />,
        );
        expect(domains).toContain('Remove news.example?');

        const emptyPage = {
            data: [],
            current_page: 1,
            last_page: 1,
            prev_page_url: null,
            next_page_url: null,
            total: 0,
        };
        expect(renderToStaticMarkup(<MonitorIPs ips={emptyPage} import={null} />)).toContain('No IP addresses yet.');
        expect(renderToStaticMarkup(<MonitorDomains domains={emptyPage} import={null} />)).toContain('No domains yet.');

        const groups = renderToStaticMarkup(
            <Groups
                groups={[{ id: 4, name: 'warmup', description: 'Shared senders', ips_count: 2, domains_count: 1 }]}
            />,
        );
        expect(groups).toContain('Warmup');
        expect(groups).toContain('Shared senders');
        expect(groups).toContain('2 IPs and 1 domain');
        expect(renderToStaticMarkup(<Groups groups={[]} />)).toContain('No groups yet.');

        const group = renderToStaticMarkup(
            <GroupShow
                group={{
                    id: 4,
                    name: 'Warmup',
                    description: 'Shared senders',
                    ips: [{ id: 1, label: 'Edge', address: '203.0.113.10', last_status: 'clean' }],
                    domains: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                }}
                available_ips={[{ id: 3, label: '', address: '2001:db8::1', last_status: 'unknown' }]}
                available_domains={[{ id: 6, label: 'Site', domain: 'www.example', last_status: 'clean' }]}
            />,
        );
        expect(group).toContain('203.0.113.10');
        expect(group).toContain('Shared senders');
        expect(group).toContain('aria-label="Edit"');
        expect(group).toContain('news.example');
        expect(group).toContain('Choose an IP');
        expect(group).toContain('Choose a domain');
        expect(group).toContain('Remove 203.0.113.10?');

        const emptyGroup = renderToStaticMarkup(
            <GroupShow
                group={{
                    id: 5,
                    name: 'Empty',
                    ips: [],
                    domains: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                }}
                available_ips={[]}
                available_domains={[]}
            />,
        );
        expect(emptyGroup).toContain('No IP addresses in this group.');
        expect(emptyGroup).toContain('Add IP addresses on');
        expect(emptyGroup).toContain('Every monitored domain is in this group.');
        expect(emptyGroup).toContain('/monitored-ips');
        expect(emptyGroup).toContain('/monitored-domains');

        const tests = renderToStaticMarkup(
            <SeedIndex
                tests={[
                    {
                        id: 1,
                        subject: '',
                        from_address: 'a@b.c',
                        status: 'complete',
                        received_at: '',
                        placements_count: 2,
                    },
                ]}
            />,
        );
        expect(tests).toContain('(no subject)');
        expect(renderToStaticMarkup(<SeedIndex tests={[]} />)).toContain('Inbound Parse');

        const list = renderToStaticMarkup(
            <SeedList
                triggers={[{ id: 1, address: 'one@seed.test' }]}
                panel={[{ provider: 'gmail', address: 'box@gmail.com' }]}
                can_rotate
            />,
        );
        expect(list).toContain('Rotate these addresses?');
        expect(list).toContain('box@gmail.com');
        expect(renderToStaticMarkup(<SeedList triggers={[]} panel={[]} can_rotate={false} />)).toContain(
            'No seed inboxes are connected yet.',
        );
    });

    it('renders a seed test and a domain monitor', () => {
        const show = renderToStaticMarkup(
            <SeedShow
                test={{
                    id: 1,
                    subject: 'Hello',
                    from_address: 'a@b.c',
                    message_id: '<m>',
                    status: 'complete',
                    received_at: '',
                    text_preview: 'body',
                    headers: { Subject: ['Hello'] },
                    authentication_results: {
                        spf: { result: 'pass' },
                        dkim: { valid: false },
                        dmarc: {},
                    },
                }}
                placements={[
                    {
                        id: 4,
                        provider: 'gmail',
                        address: 'box@gmail.com',
                        status: 'inbox',
                        folder: null,
                        headers: null,
                        metadata: { size: 12, flags: ['Seen'], internal_date: '2026-12-09T21:00:01.000Z' },
                        checked_at: null,
                    },
                    {
                        id: 5,
                        provider: 'outlook',
                        address: 'box@outlook.com',
                        status: 'pending',
                        folder: 'Inbox',
                        headers: { From: ['a@b.c'] },
                        metadata: null,
                        checked_at: null,
                    },
                ]}
            />,
        );
        expect(show).toContain('pass');
        expect(show).toContain('fail');
        expect(show).toContain('Not seen yet');
        expect(show).toContain('12 bytes');
        expect(show).toContain('Subject: Hello');

        const monitor = renderToStaticMarkup(
            <MonitorShow
                kind="domain"
                monitor={{
                    id: 2,
                    label: 'News',
                    domain: 'news.example',
                    last_status: 'listed',
                    groups: [{ id: 4, name: 'Warmup' }],
                }}
                groups={[{ id: 4, name: 'Warmup' }]}
                checks={[
                    {
                        id: 1,
                        status: 'listed',
                        return_code: '127.0.0.2',
                        note: 'black',
                        checked_at: '2026-12-09T21:00:01.000Z',
                        blocklist: {
                            name: 'DBL',
                            zone: 'dbl.spamhaus.org',
                            delist_url: 'https://example.test/?q={target}',
                        },
                    },
                ]}
                listings={[
                    {
                        name: 'DBL',
                        zone: 'dbl.spamhaus.org',
                        return_code: '127.0.0.2',
                        note: 'black',
                        started_at: '2026-12-09T20:00:01.000Z',
                        ended_at: '2026-12-09T21:00:01.000Z',
                    },
                    {
                        name: 'SURBL',
                        zone: 'multi.surbl.org',
                        delist_url: 'https://example.test/{target}',
                        started_at: '2026-12-09T18:00:01.000Z',
                    },
                ]}
            />,
        );
        expect(monitor).toContain('news.example');
        expect(monitor).toContain('aria-label="Edit"');
        expect(monitor).toContain('aria-label="Remove"');
        expect(monitor).toContain('Warmup');
        expect(monitor).toContain('still listed');
        expect(monitor).toContain('until');
        expect(monitor).toContain('https://example.test/?q=news.example');
        expect(monitor).toContain('https://example.test/news.example');
    });

    it('renders seed inboxes with and without rows', () => {
        const html = renderToStaticMarkup(
            <SeedInboxes
                inboxes={[
                    {
                        id: 1,
                        provider: 'gmail',
                        address: 'box@gmail.com',
                        host: 'imap.gmail.com',
                        port: 993,
                        encryption: 'tls',
                        username: 'box',
                        active: true,
                    },
                ]}
            />,
        );
        expect(html).toContain('box@gmail.com');
        expect(html).toContain('Test connection');
        expect(renderToStaticMarkup(<SeedInboxes inboxes={[]} />)).toContain('No seed inboxes yet.');
    });
});
