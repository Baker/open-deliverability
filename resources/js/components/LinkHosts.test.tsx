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
});
