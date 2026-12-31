import { describe, it } from 'vitest';

import { startThemeSync } from './theme';

describe('theme server', () => {
    it('startThemeSync is a no-op without window', () => {
        const w = globalThis.window;
        // @ts-expect-error exercising the server guard
        delete globalThis.window;
        try {
            startThemeSync();
        } finally {
            globalThis.window = w;
        }
    });
});
