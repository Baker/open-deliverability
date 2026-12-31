import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { AuthAlignmentPanel, type SeedAuthAlignmentData } from './AuthAlignment';

const base: SeedAuthAlignmentData = {
    from_domain: 'news.example.co.uk',
    comparison_basis: 'DMARC policy (SPF relaxed, DKIM relaxed)',
    spf_alignment_mode: 'relaxed',
    dkim_alignment_mode: 'relaxed',
    spf: { result: 'pass', domain: 'mail.example.co.uk', authenticated: true, aligned: 'aligned' },
    dkim: [{ domain: 'example.co.uk', selector: 'mx', valid: true, aligned: 'aligned' }],
};

describe('AuthAlignmentPanel', () => {
    it('renders aligned details and authenticated summary', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    authenticated_alignment: { spf: true, dkim: true },
                }}
            />,
        );
        expect(html).toContain('SPF and DKIM alignment with From');
        expect(html).toContain('Authenticated alignment');
        expect(html).toContain('Selector mx');
        expect(html).toContain('Aligned');
    });

    it('renders not aligned and strict modes without summary', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    spf_alignment_mode: 'strict',
                    dkim_alignment_mode: 'strict',
                    spf: { ...base.spf, aligned: 'not_aligned' },
                    dkim: [{ domain: 'other.co.uk', selector: 'unknown', valid: true, aligned: 'not_aligned' }],
                }}
            />,
        );
        expect(html).toContain('SPF (strict)');
        expect(html).toContain('Not aligned');
        expect(html).not.toContain('Authenticated alignment');
    });

    it('renders unknown auth and empty dkim list', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    from_domain: '',
                    comparison_basis: 'Default comparison (relaxed)',
                    spf_alignment_mode: 'relaxed',
                    dkim_alignment_mode: 'relaxed',
                    spf: { result: 'unknown', domain: '', authenticated: false, aligned: 'unknown' },
                    dkim: [],
                }}
            />,
        );
        expect(html).toContain('No signature details stored');
        expect(html).toContain('Unknown');
        expect(html).not.toContain('From domain:');
    });
});
