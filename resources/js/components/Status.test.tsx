import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Status, { dnsHealthBadgeTone } from './Status';

describe('Status', () => {
    it('maps dns health badge tones for permerror and warnings', () => {
        expect(dnsHealthBadgeTone('ok', true)).toBe('permerror');
        expect(dnsHealthBadgeTone('permerror')).toBe('permerror');
        expect(dnsHealthBadgeTone('ok', false, true)).toBe('warning');
        expect(dnsHealthBadgeTone('error')).toBe('error');
        expect(dnsHealthBadgeTone('ok')).toBe('ok');
    });

    it('renders permerror and warning tone classes', () => {
        const perm = renderToStaticMarkup(<Status value="permerror" label="Too many DNS lookups" />);
        expect(perm).toContain('amber');

        const warn = renderToStaticMarkup(<Status value="warning" label="Allows any sender (+all)" />);
        expect(warn).toContain('amber');
    });
});
