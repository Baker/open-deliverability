import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { UnsubscribeCheckPanel, type SeedUnsubscribeCheckData } from './UnsubscribeCheck';

describe('UnsubscribeCheckPanel', () => {
    it('renders not recorded without warning text', () => {
        const html = renderToStaticMarkup(
            <UnsubscribeCheckPanel check={{ status: 'not_recorded', label: 'Not recorded' }} />,
        );
        expect(html).toContain('Not recorded');
        expect(html).not.toContain('RFC 8058');
    });

    it('renders pass state', () => {
        const check: SeedUnsubscribeCheckData = {
            status: 'pass',
            label: 'One-click unsubscribe',
        };
        const html = renderToStaticMarkup(<UnsubscribeCheckPanel check={check} />);
        expect(html).toContain('One-click unsubscribe');
        expect(html).toContain('List-Unsubscribe-Post');
    });

    it('renders unknown neutral state', () => {
        const html = renderToStaticMarkup(
            <UnsubscribeCheckPanel
                check={{
                    status: 'unknown',
                    label: 'One-click headers present',
                    message: "Couldn't confirm DKIM covers them (signed header list not recorded for this test).",
                }}
            />,
        );
        expect(html).toContain('One-click headers present');
        expect(html).not.toContain('RFC 8058');
    });

    it('renders warning with message and next step', () => {
        const html = renderToStaticMarkup(
            <UnsubscribeCheckPanel
                check={{
                    status: 'warning',
                    label: 'Needs attention',
                    warning_code: 'absent',
                    message: 'List-Unsubscribe is missing.',
                    next_step: 'RFC 8058: add headers.',
                }}
            />,
        );
        expect(html).toContain('Needs attention');
        expect(html).toContain('List-Unsubscribe is missing.');
        expect(html).toContain('RFC 8058: add headers.');
    });
});
