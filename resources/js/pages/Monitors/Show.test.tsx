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
        expect(html).toContain('role="tooltip"');
        expect(html).toContain('This IP has not been listed.');
    });

    it('leaves the time off when nothing has been checked', () => {
        const html = page([]);

        expect(html).not.toContain('Last checked');
        expect(html).not.toContain('History');
    });
});
