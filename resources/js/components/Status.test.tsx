import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Status from './Status';

describe('Status', () => {
    it('renders known and fallback tones', () => {
        const cases = [
            'forward_confirmed',
            'partial_no_match',
            'skipped',
            'listed',
            'error',
            'clean',
            'mystery',
        ] as const;
        for (const value of cases) {
            const html = renderToStaticMarkup(<Status value={value} label={`Label ${value}`} />);
            expect(html).toContain(`Label ${value}`);
            expect(html).toContain('rounded-full');
        }
        const bare = renderToStaticMarkup(<Status value="listed" />);
        expect(bare).toContain('listed');
    });
});
