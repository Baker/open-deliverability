import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { AuthAlignmentPanel, type SeedAuthAlignmentData } from './AuthAlignment';

const base: SeedAuthAlignmentData = {
    from_domain: 'news.example.co.uk',
    comparison_basis: 'DMARC policy (SPF relaxed, DKIM relaxed)',
    spf_alignment_mode: 'relaxed',
    dkim_alignment_mode: 'relaxed',
    spf: { result: 'pass', domain: 'mail.example.co.uk', authenticated: true, aligned: 'aligned' },
    dkim: [
        {
            domain: 'example.co.uk',
            selector: 'mx',
            valid: true,
            valid_known: true,
            failed: false,
            aligned: 'aligned',
        },
    ],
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
        expect(html).toContain('MAIL FROM (Return-Path) domain');
        expect(html).toContain('signature valid');
    });

    it('renders not aligned and strict modes without summary', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    spf_alignment_mode: 'strict',
                    dkim_alignment_mode: 'strict',
                    spf: { ...base.spf, aligned: 'not_aligned' },
                    dkim: [
                        {
                            domain: 'other.co.uk',
                            selector: 'unknown',
                            valid: true,
                            valid_known: true,
                            failed: false,
                            aligned: 'not_aligned',
                        },
                    ],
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
                    comparison_basis: 'No DMARC record found, so relaxed alignment (organizational domain) is used.',
                    spf_alignment_mode: 'relaxed',
                    dkim_alignment_mode: 'relaxed',
                    spf: { result: 'unknown', domain: '', authenticated: false, aligned: 'unknown' },
                    dkim: [],
                }}
            />,
        );
        expect(html).toContain('No signature details stored');
        expect(html).toContain('Unknown');
        expect(html).toContain('Couldn&#x27;t read the From address');
    });

    it('renders when dkim is null or undefined', () => {
        for (const dkim of [null, undefined] as const) {
            const html = renderToStaticMarkup(
                <AuthAlignmentPanel
                    alignment={{
                        ...base,
                        dkim: dkim as unknown as SeedAuthAlignmentData['dkim'],
                    }}
                />,
            );
            expect(html).toContain('No signature details stored');
        }
    });

    it('shows unknown when dkim valid_known is false', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    dkim: [
                        {
                            domain: 'example.co.uk',
                            selector: 'mx',
                            valid: false,
                            valid_known: false,
                            failed: false,
                            aligned: 'aligned',
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('signature validity unknown');
    });

    it('renders softfail without bare Aligned label', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    spf: { result: 'softfail', domain: 'mail.example.co.uk', authenticated: false, aligned: 'aligned' },
                }}
            />,
        );
        expect(html).toContain('Domain matches, but SPF softfail');
    });

    it('renders IDN from domain and header attribution', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    from_domain: 'xn--bcher-kva.example',
                    from_domain_unicode: 'bücher.example',
                    dkim: [
                        {
                            domain: 'sendgrid.net',
                            selector: 'sg',
                            valid: false,
                            valid_known: true,
                            failed: true,
                            error: 'signature verification failed',
                            aligned: 'unknown',
                            domain_from_header: true,
                            selector_from_header: true,
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('bücher.example');
        expect(html).toContain('xn--bcher-kva.example');
        expect(html).toContain('(from header)');
    });

    it('renders failed signature', () => {
        const html = renderToStaticMarkup(
            <AuthAlignmentPanel
                alignment={{
                    ...base,
                    dkim: [
                        {
                            domain: 'sendgrid.net',
                            selector: 'sg',
                            valid: false,
                            valid_known: true,
                            failed: true,
                            error: 'signature verification failed',
                            aligned: 'unknown',
                        },
                    ],
                }}
            />,
        );
        expect(html).toContain('Signature failed');
    });
});
