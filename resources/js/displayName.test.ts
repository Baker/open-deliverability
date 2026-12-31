import { describe, expect, it } from 'vitest';

import { displayName } from './displayName';

describe('displayName', () => {
    it('capitalizes the first character', () => {
        expect(displayName('ada')).toBe('Ada');
        expect(displayName('')).toBe('');
        expect(displayName('Émile')).toBe('Émile');
    });
});
