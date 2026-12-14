import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show from './Show';

const checkedAt = '2026-12-09T21:00:01.000Z';

function page(checks: Parameters<typeof Show>[0]['checks']) {
    return renderToStaticMarkup(
        <Show
            kind="ip"
            monitor={{ id: 1, label: '', address: '170.203.16.123', last_status: 'clean' }}
            checks={checks}
            listings={[]}
        />,
    );
}

describe('last checked', () => {
    it('puts the time on the status and under history', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: checkedAt,
                blocklist: { name: 'Spamhaus ZEN', zone: 'zen.spamhaus.org' },
            },
        ]);
        const when = new Date(checkedAt).toLocaleString();

        expect(html).toContain(`Last checked ${when}`);
        expect(html.match(/Last checked/g)?.length).toBe(2);
        expect(html).toContain('Columns');
        expect(html).toContain('>Zone<');
        expect(html).not.toContain('>Code<');
        expect(html).toContain('role="tooltip"');
        expect(html).toContain('This IP has not been listed.');
    });

    it('fills the monitored address into the delist link', () => {
        const html = page([
            {
                id: 1,
                status: 'listed',
                return_code: '127.0.0.2',
                checked_at: checkedAt,
                blocklist: {
                    name: 'Spamhaus ZEN',
                    zone: 'zen.spamhaus.org',
                    delist_url: 'https://check.spamhaus.org/listed/?searchterm={target}',
                },
            },
        ]);

        expect(html).toContain('href="https://check.spamhaus.org/listed/?searchterm=170.203.16.123"');
        expect(html).toContain('Delist');
    });

    it('leaves the time off when nothing has been checked', () => {
        const html = page([]);

        expect(html).not.toContain('Last checked');
        expect(html).not.toContain('History');
    });

    it('puts a hit ahead of a clean lookup', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: checkedAt,
                blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
            },
            {
                id: 2,
                status: 'listed',
                return_code: '127.0.0.2',
                checked_at: checkedAt,
                blocklist: { name: 'Spamhaus ZEN', zone: 'zen.spamhaus.org' },
            },
        ]);

        expect(html.indexOf('Spamhaus ZEN')).toBeLessThan(html.indexOf('PSBL'));
    });

    it('leaves an unreadable check time off the status', () => {
        const html = page([
            {
                id: 1,
                status: 'clean',
                return_code: null,
                checked_at: 'not-a-date',
                blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
            },
        ]);

        expect(html.match(/Last checked/g)?.length).toBe(1);
        expect(html).not.toContain('role="tooltip"');
    });
});
