import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { ProvisionalBadge } from './ProvisionalBadge';

describe('ProvisionalBadge', () => {
    it('renders compact and full explanations', () => {
        const compact = renderToStaticMarkup(<ProvisionalBadge compact pending={1} total={2} />);
        expect(compact).toContain('Provisional');
        expect(compact).toContain('sr-only');
        expect(compact).toContain('1 of 2 seed inboxes still pending');

        const full = renderToStaticMarkup(<ProvisionalBadge pending={1} total={2} />);
        expect(full).toContain('1 of 2 seed inboxes still pending');
    });
});
