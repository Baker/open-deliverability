import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Tip, { iconButtonClass } from './Tip';

describe('Tip', () => {
    it('renders tooltip label and danger button classes', () => {
        const html = renderToStaticMarkup(
            <Tip label="Help">
                <button type="button">x</button>
            </Tip>,
        );
        expect(html).toContain('Help');
        expect(iconButtonClass()).toContain('hover:text-stone-800');
        expect(iconButtonClass(true)).toContain('hover:text-red-700');
    });
});
