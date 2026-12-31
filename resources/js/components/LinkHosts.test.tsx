import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { LinkHostsPanel, linkHostsSummary } from './LinkHosts';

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
        expect(listed).toContain('Showing 2 link hosts: 2 third-party');
        expect(listed).toContain('click-tracking hosts');
        expect(listed).toContain('track.example.com');
        expect(listed).toContain('Third-party');
        expect(listed).toContain('8.8.8.8');
        expect(listed).toContain('3 more unique hosts were not listed');

        const oneOmitted = renderToStaticMarkup(
            <LinkHostsPanel
                linkHosts={{
                    recorded: true,
                    hosts: [{ host: 'a.example', count: 1, is_ip: false, same_org_as_from: false }],
                    omitted: 1,
                }}
            />,
        );
        expect(oneOmitted).toContain('1 more unique host was not listed.');
        expect(oneOmitted).not.toContain('1 more unique hosts were not listed');
    });

    it('summarizes same-org hosts with backend From domain', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                fromDomain="news.example.co.uk"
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

    it('summarizes same-org hosts with IDN From domain in unicode and punycode', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                fromDomain="xn--bcher-kva.example"
                fromDomainUnicode="bücher.example"
                linkHosts={{
                    recorded: true,
                    hosts: [{ host: 'shop.example', count: 1, is_ip: false, same_org_as_from: false }],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('1 third-party');
        const summary = linkHostsSummary(
            {
                recorded: true,
                hosts: [{ host: 'xn--bcher-kva.example', count: 1, is_ip: false, same_org_as_from: true }],
                omitted: 0,
            },
            'xn--bcher-kva.example',
            'bücher.example',
        );
        expect(summary).toBe('1 link host: 1 same organization as From bücher.example (xn--bcher-kva.example).');
    });

    it('falls back to same organization as From when domain prop is empty', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                linkHosts={{
                    recorded: true,
                    hosts: [{ host: 'news.example.co.uk', count: 1, is_ip: false, same_org_as_from: true }],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('1 link host: 1 same organization as From.');
    });

    it('renders narrow layout list with full alignment labels', () => {
        const markup = renderToStaticMarkup(
            <LinkHostsPanel
                fromDomain="news.example.co.uk"
                linkHosts={{
                    recorded: true,
                    hosts: [
                        { host: 'news.example.co.uk', count: 1, is_ip: false, same_org_as_from: true },
                        { host: '8.8.8.8', count: 1, is_ip: true, same_org_as_from: false },
                    ],
                    omitted: 0,
                }}
            />,
        );
        expect(markup).toContain('sm:hidden');
        expect(markup).toContain('Alignment with From</dt>');
        expect(markup).toContain('Same organizational domain as From</dd>');
        expect(markup).toContain('8.8.8.8');
    });

    it('uses Showing 50 link hosts when hosts are capped with omitted count', () => {
        const hosts = Array.from({ length: 50 }, (_, index) => ({
            host: `host${index}.example`,
            count: 1,
            is_ip: false,
            same_org_as_from: false,
        }));
        const summary = linkHostsSummary({ recorded: true, hosts, omitted: 12 }, 'example.com');
        expect(summary).toBe('Showing 50 link hosts: 50 third-party.');
    });
});
