// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { SendingIpPanel } from './SendingIp';

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
});

afterEach(() => {
    act(() => root.unmount());
    host.remove();
});

function render(node: ReactNode) {
    act(() => {
        root.render(node);
    });
}

describe('SendingIpPanel pending (client)', () => {
    it('shows the pending reverse-DNS message in the DOM', () => {
        render(
            <SendingIpPanel
                sendingIp={{
                    recorded: true,
                    address: '93.184.216.50',
                    family: 'ipv4',
                    fcrdns: { state: 'pending' },
                }}
            />,
        );
        expect(host.textContent).toContain('Checking reverse DNS');
    });
});
