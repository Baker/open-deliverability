import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import DNSHealthCheckBlock, { dnsUnrecognizedText } from './DNSHealthCheckBlock';

describe('DNSHealthCheckBlock', () => {
    it('renders custom badge tone, stale, and last-good sections', () => {
        const html = renderToStaticMarkup(
            <DNSHealthCheckBlock
                title="Sender policy (SPF)"
                status="ok"
                badgeLabel="Allows any sender (+all)"
                badgeTone="warning"
                detail="Detail copy."
                stale
                lastGoodAt="2026-01-01T00:00:00Z"
                lastGood={<p>Last good body</p>}
            >
                <p>Child content</p>
            </DNSHealthCheckBlock>,
        );
        expect(html).toContain('amber');
        expect(html).toContain('Stale');
        expect(html).toContain('Last successful check');
        expect(html).toContain('Child content');
    });

    it('renders unrecognized status without a standard badge', () => {
        const html = renderToStaticMarkup(
            <DNSHealthCheckBlock
                title="Mail servers (MX)"
                status="weird"
                badgeLabel="ignored"
                unrecognized
                detail={dnsUnrecognizedText}
            />,
        );
        expect(html).toContain('isn&#x27;t recognized');
    });
});
