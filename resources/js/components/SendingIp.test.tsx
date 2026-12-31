import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { SendingIpPanel, type SeedSendingIPData } from './SendingIp';

describe('SendingIpPanel', () => {
    it('returns nothing when diagnostics were not recorded', () => {
        const html = renderToStaticMarkup(<SendingIpPanel sendingIp={{ recorded: false }} />);
        expect(html).toBe('');
    });

    it('renders unknown address without family badge', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: 'unknown',
                }}
            />,
        );
        expect(html).toContain('Sending IP');
        expect(html).toContain('unknown');
        expect(html).not.toContain('IPv4');
    });

    it('renders partial_note when truncated summary fields are absent', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.36',
                    family: 'ipv4',
                    fcrdns: {
                        state: 'ready',
                        status: 'mismatch',
                        label: 'Reverse DNS does not match this IP',
                        detail: 'Mismatch detail.',
                        partial_note: 'We checked the first 10 PTR names; none matched.',
                    },
                }}
            />,
        );
        expect(html).toContain('We checked the first 10 PTR names');
    });

    it('renders the checked-at timestamp when present', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.34',
                    family: 'ipv4',
                    fcrdns: {
                        state: 'ready',
                        status: 'forward_confirmed',
                        label: 'Reverse DNS confirmed',
                        detail: 'Confirmed.',
                        checked_at: '2026-01-02T11:00:00Z',
                    },
                }}
            />,
        );
        expect(html).toContain('Checked');
    });

    it('renders IPv4 confirmed state copy', () => {
        const data: SeedSendingIPData = {
            recorded: true,
            address: '93.184.216.34',
            family: 'ipv4',
            fcrdns: {
                state: 'ready',
                status: 'forward_confirmed',
                label: 'Reverse DNS confirmed',
                detail: "This IP's PTR name resolves back to it (forward-confirmed reverse DNS). Use mail.example.com in your server's HELO/EHLO.",
                confirmed: 'mail.example.com',
                ptr_lines: [{ name: 'mail.example.com', detail: 'Resolves to this IP.' }],
            },
        };
        const html = renderToStaticMarkup(<SendingIpPanel sendingIp={data} />);
        expect(html).toContain('93.184.216.34');
        expect(html).toContain('IPv4');
        expect(html).toContain('Reverse DNS confirmed');
        expect(html).toContain('mail.example.com');
    });

    it('renders missing, mismatch, partial, error, skipped, pending states', () => {
        const cases: SeedSendingIPData[] = [
            {
                recorded: true,
                address: '93.184.216.35',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'missing',
                    label: 'No reverse DNS (PTR) record',
                    detail: 'Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS.',
                },
            },
            {
                recorded: true,
                address: '93.184.216.36',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'mismatch',
                    label: 'Reverse DNS does not match this IP',
                    detail: 'Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS.',
                    ptr_lines: [{ name: 'wrong.example.com', detail: 'Does not resolve to this IP.' }],
                },
            },
            {
                recorded: true,
                address: '93.184.216.39',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'partial_no_match',
                    label: 'No match in the first 10 PTR names',
                    detail: 'Only the first 10 PTR names were checked, and none resolves back to this IP.',
                    partial_summary: '2 more names were not checked.',
                    truncated: true,
                },
            },
            {
                recorded: true,
                address: '93.184.216.40',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'partial_no_match',
                    label: 'No match in the first 10 PTR names',
                    detail: 'Only the first 10 PTR names were checked, and none resolves back to this IP.',
                    partial_summary: '1 more name was not checked.',
                    partial_unchecked_hint: 'The names under "We did not check" might still match this IP.',
                    partial_unchecked_names: ['extra.example.com'],
                    partial_footer: 'Check again after removing unused PTR records at your provider.',
                    truncated: true,
                },
            },
            {
                recorded: true,
                address: '93.184.216.34',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'forward_confirmed',
                    label: 'Reverse DNS confirmed',
                    detail: 'Confirmed.',
                    ptr_caveat: "One or more PTR names couldn't be checked.",
                },
            },
            {
                recorded: true,
                address: '93.184.216.37',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'error',
                    label: "Couldn't check reverse DNS",
                    detail: 'DNS lookup timed out.',
                    retry_hint: 'Send another seed test from this IP to check again.',
                },
            },
            {
                recorded: true,
                address: '10.0.0.5',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'skipped',
                    label: 'Not checked: not a public sending IP',
                    detail: 'This is a private address.',
                },
            },
            {
                recorded: true,
                address: '2620:0:862:ed1a::1',
                family: 'ipv6',
                fcrdns: { state: 'pending' },
            },
            {
                recorded: true,
                address: '93.184.216.36',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'mismatch',
                    label: 'Reverse DNS does not match this IP',
                    detail: 'Mismatch detail.',
                    partial_note: 'We checked the first 10 PTR names; none matched.',
                },
            },
        ];
        for (const sendingIp of cases) {
            const html = renderToStaticMarkup(<SendingIpPanel sendingIp={sendingIp} />);
            const fcrdns = sendingIp.recorded ? sendingIp.fcrdns : undefined;
            if (fcrdns?.state === 'pending') {
                expect(html).toContain('Checking reverse DNS');
            }
            if (fcrdns?.state === 'ready') {
                const needle = fcrdns.label.includes("'") ? fcrdns.label.split("'")[0] : fcrdns.label;
                expect(html).toContain(needle);
            }
            if (fcrdns?.state === 'ready' && fcrdns.partial_summary) {
                expect(html).toContain(fcrdns.partial_summary);
            }
        }
    });

    it('renders IPv4-translated skip copy from the server', () => {
        const html = renderToStaticMarkup(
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
        expect(html).toContain('public sending IP');
        expect(html).toContain('isn&#x27;t a public sending IP');
        expect(html).toContain('IPv6');
    });

    it('falls back to server label for unknown FCrDNS status', () => {
        const html = renderToStaticMarkup(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.1',
                    fcrdns: {
                        state: 'ready',
                        status: 'custom_status',
                        label: 'Custom server label',
                        detail: '',
                    },
                }}
            />,
        );
        expect(html).toContain('Custom server label');
    });
});
