import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import { SendingIpPanel, type SeedSendingIPData } from './SendingIp';

describe('SendingIpPanel', () => {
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

    it('renders IPv4 confirmed state copy', () => {
        const data: SeedSendingIPData = {
            recorded: true,
            address: '192.0.2.1',
            family: 'ipv4',
            fcrdns: {
                state: 'ready',
                status: 'forward_confirmed',
                label: 'Reverse DNS confirmed',
                explanation: "This IP's PTR name resolves back to it (forward-confirmed reverse DNS).",
                confirmed_ptr: 'mail.example.com',
                ptr_names: ['mail.example.com'],
            },
        };
        const html = renderToStaticMarkup(<SendingIpPanel sendingIp={data} />);
        expect(html).toContain('192.0.2.1');
        expect(html).toContain('IPv4');
        expect(html).toContain('Reverse DNS confirmed');
        expect(html).toContain('mail.example.com');
    });

    it('renders missing, mismatch, error, skipped, pending, and truncated states', () => {
        const cases: SeedSendingIPData[] = [
            {
                recorded: true,
                address: '192.0.2.2',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'missing',
                    label: 'No reverse DNS (PTR) record',
                    explanation:
                        'Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname.',
                },
            },
            {
                recorded: true,
                address: '192.0.2.3',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'mismatch',
                    label: 'Reverse DNS does not match this IP',
                    explanation:
                        "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname, or update that hostname's A/AAAA record to point to this IP.",
                    ptr_names: ['wrong.example.com'],
                },
            },
            {
                recorded: true,
                address: '192.0.2.4',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'error',
                    label: "Couldn't check reverse DNS",
                    explanation: '',
                    error_message: 'DNS lookup failed.',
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
                    label: 'Not checked: private or local IP',
                    explanation: '',
                },
            },
            {
                recorded: true,
                address: '2001:db8::1',
                family: 'ipv6',
                fcrdns: { state: 'pending' },
            },
            {
                recorded: true,
                address: '192.0.2.10',
                family: 'ipv4',
                fcrdns: {
                    state: 'ready',
                    status: 'mismatch',
                    label: 'Reverse DNS does not match this IP',
                    explanation:
                        "Some mailbox providers reject or spam-filter mail from IPs without matching reverse DNS. Ask your hosting or IP provider to set the PTR record for this IP to your mail hostname, or update that hostname's A/AAAA record to point to this IP.",
                    ptr_names: Array.from({ length: 12 }, (_, i) => `ptr${i}.example.com`),
                    unchecked_ptr: 2,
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
                const needle = fcrdns.label.includes("'")
                    ? fcrdns.label.split("'")[0]
                    : fcrdns.label;
                expect(html).toContain(needle);
            }
            if (fcrdns?.state === 'ready' && fcrdns.unchecked_ptr) {
                expect(html).toContain('not checked');
            }
        }
    });
});
