import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Dashboard from './Dashboard';

const counts = { ips: 0, domains: 0, listed_ips: 0, listed_domains: 0 };

function markup(checks: Parameters<typeof Dashboard>[0]['checks']) {
    return renderToStaticMarkup(<Dashboard counts={counts} listed={[]} checks={checks} tests={[]} />);
}

describe('recent checks', () => {
    it('shows the address, when it was scanned, the hit count, the result, and a link', () => {
        const checkedAt = '2026-12-09T21:00:01.000Z';
        const html = markup([
            {
                target: '203.0.113.10',
                href: '/monitored-ips/2',
                listed: 0,
                total: 4,
                status: 'clean',
                checked_at: checkedAt,
            },
            {
                target: 'news.example.com',
                href: '/monitored-domains/4',
                listed: 2,
                total: 3,
                status: 'listed',
                checked_at: checkedAt,
            },
        ]);

        expect(html).toContain('href="/monitored-ips/2"');
        expect(html).toContain('203.0.113.10');
        expect(html).toContain(new Date(checkedAt).toLocaleString());
        expect(html).toContain('0/4');
        expect(html).toContain('clean');
        expect(html).toContain('href="/monitored-domains/4"');
        expect(html).toContain('news.example.com');
        expect(html).toContain('2/3');
        expect(html).toContain('listed');
    });

    it('says there are no checks yet when nothing has been scanned', () => {
        expect(markup([])).toContain('No blocklist checks yet.');
    });

    it('names a scan whose address is missing', () => {
        const html = markup([
            {
                target: '',
                href: '/monitored-ips/9',
                listed: 1,
                total: 4,
                status: 'error',
                checked_at: '2026-12-09T21:00:01.000Z',
            },
        ]);

        expect(html).toContain('Monitor');
        expect(html).toContain('1/4');
        expect(html).toContain('error');
        expect(html).toContain('href="/monitored-ips/9"');
    });
});
