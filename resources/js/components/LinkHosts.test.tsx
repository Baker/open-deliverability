import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkHostsPanel } from './LinkHosts';

describe('LinkHostsPanel', () => {
    it('shows not recorded, empty, and listed hosts', () => {
        const notRecorded = renderToStaticMarkup(<LinkHostsPanel linkHosts={{ recorded: false }} />);
        expect(notRecorded).toContain('not recorded for this test');

        const empty = renderToStaticMarkup(<LinkHostsPanel linkHosts={{ recorded: true, hosts: [], omitted: 0 }} />);
        expect(empty).toContain('No links found');

        const listed = renderToStaticMarkup(
            <LinkHostsPanel
                linkHosts={{
                    recorded: true,
                    hosts: [
                        { host: 'track.example.com', count: 2, is_ip: false, same_org_as_from: false },
                        { host: '8.8.8.8', count: 1, is_ip: true, same_org_as_from: false },
                    ],
                    omitted: 3,
                }}
            />,
        );
        expect(listed).toContain('2 link hosts: 2 third-party');
        expect(listed).toContain('click-tracking hosts');
        expect(listed).toContain('track.example.com');
        expect(listed).toContain('Third-party');
        expect(listed).toContain('8.8.8.8');
        expect(listed).toContain('3 more were not listed');
    });

    it('summarizes same-org hosts with the From domain', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                fromAddress="ada@news.example.co.uk"
                linkHosts={{
                    recorded: true,
                    hosts: [
                        { host: 'news.example.co.uk', count: 2, is_ip: false, same_org_as_from: true },
                        { host: 'vendor.example', count: 1, is_ip: false, same_org_as_from: false },
                    ],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('2 link hosts: 1 same organization as From news.example.co.uk, 1 third-party');
        expect(markup).toContain('Same organizational domain as From');
    });

    it('falls back to From when from address is omitted', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                linkHosts={{
                    recorded: true,
                    hosts: [{ host: 'news.example.co.uk', count: 1, is_ip: false, same_org_as_from: true }],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('1 link host: 1 same organization as From From');
    });

    it('uses singular link host copy and From without an at-sign address', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                fromAddress="news.example.co.uk"
                linkHosts={{
                    recorded: true,
                    hosts: [{ host: 'track.example.com', count: 1, is_ip: false, same_org_as_from: false }],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('1 link host: 1 third-party');
    });
});
