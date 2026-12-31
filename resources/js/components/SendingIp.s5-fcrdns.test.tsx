import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { SendingIpPanel } from './SendingIp';

describe('SendingIpPanel FCrDNS states', () => {
    it('shows pending copy while reverse DNS is still running', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.1',
                    family: 'ipv4',
                    fcrdns: { state: 'pending' },
                }}
            />,
        );
        expect(html).toContain('Checking reverse DNS');
    });

    it('renders partial_no_match with plural unchecked summary', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.39',
                    fcrdns: {
                        state: 'ready',
                        status: 'partial_no_match',
                        label: 'No match in the first 10 PTR names',
                        detail: 'Only the first 10 PTR names were checked, and none resolves back to this IP.',
                        partial_summary: '2 more names were not checked.',
                    },
                }}
            />,
        );
        expect(html).toContain('No match in the first 10 PTR names');
        expect(html).toContain('2 more names were not checked.');
    });

    it('renders partial_no_match with singular summary, chips, and footer', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.40',
                    fcrdns: {
                        state: 'ready',
                        status: 'partial_no_match',
                        label: 'No match in the first 10 PTR names',
                        detail: 'Only the first 10 PTR names were checked, and none resolves back to this IP.',
                        partial_summary: '1 more name was not checked.',
                        partial_unchecked_hint: 'The names under "We did not check" might still match this IP.',
                        partial_unchecked_names: ['unchecked.example.com'],
                        partial_footer: 'Check again after removing unused PTR records at your provider.',
                    },
                }}
            />,
        );
        expect(html).toContain('1 more name was not checked.');
        expect(html).toContain('We did not check');
        expect(html).toContain('unchecked.example.com');
        expect(html).toContain('Check again after removing unused PTR records');
    });

    it('renders skipped translated and private skip details', () => {
        const translated = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '::ffff:0:93.184.216.41',
                    family: 'ipv6',
                    fcrdns: {
                        state: 'ready',
                        status: 'skipped',
                        label: 'Not checked: not a public sending IP',
                        detail: "This address isn't a public sending IP.",
                    },
                }}
            />,
        );
        expect(translated).toContain('isn&#x27;t a public sending IP');

        const privateIp = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '10.0.0.5',
                    fcrdns: {
                        state: 'ready',
                        status: 'skipped',
                        label: 'Not checked: not a public sending IP',
                        detail: 'This is a private address.',
                    },
                }}
            />,
        );
        expect(privateIp).toContain('private address');
    });

    it('renders lookup errors with retry guidance', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.37',
                    fcrdns: {
                        state: 'ready',
                        status: 'error',
                        label: "Couldn't check reverse DNS",
                        detail: 'DNS lookup timed out.',
                        retry_hint: 'Send another seed test from this IP to check again.',
                    },
                }}
            />,
        );
        expect(html).toContain('Couldn');
        expect(html).toContain('DNS lookup timed out');
        expect(html).toContain('Send another seed test');
    });

    it('lists PTR lines for mismatch results', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.36',
                    fcrdns: {
                        state: 'ready',
                        status: 'mismatch',
                        label: 'Reverse DNS does not match this IP',
                        detail: 'Mismatch.',
                        ptr_lines: [{ name: 'wrong.example.com', detail: 'Does not resolve to this IP.' }],
                    },
                }}
            />,
        );
        expect(html).toContain('PTR name');
        expect(html).toContain('wrong.example.com');
    });
});
