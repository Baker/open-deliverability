// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('@inertiajs/react', async () => {
    const actual = await vi.importActual<typeof import('@inertiajs/react')>('@inertiajs/react');
    return {
        ...actual,
        usePage: () => ({ props: { errors: {} } }),
    };
});

import Security from './Security';

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
    HTMLDialogElement.prototype.showModal = function showModal() {
        this.setAttribute('open', '');
    };
    HTMLDialogElement.prototype.close = function close() {
        this.removeAttribute('open');
    };
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
});

afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
});

function render(node: ReactNode) {
    act(() => {
        root.render(node);
    });
}

const revealed = {
    enabled: true,
    setup: null,
    recoveryCodes: ['aaaaa-bbbbb', 'ccccc-ddddd'],
    recoveryCodesGeneratedAt: '2026-12-28T05:00:00Z',
    recoveryCodesFilename: 'open-deliverability-ada@example.com-2026-12-28.txt',
    recoveryCodesRemaining: 2,
};

describe('security recovery codes', () => {
    it('copies the visible recovery codes', async () => {
        const written: string[] = [];
        Object.defineProperty(navigator, 'clipboard', {
            configurable: true,
            value: {
                writeText: async (value: string) => {
                    written.push(value);
                },
            },
        });

        render(<Security {...revealed} />);
        const copy = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Copy recovery codes',
        );
        await act(async () => {
            copy?.click();
        });

        expect(written).toEqual(['aaaaa-bbbbb\nccccc-ddddd']);
        expect(host.textContent).toContain('Copied');
    });

    it('leaves the copy button unchanged when the clipboard rejects', async () => {
        Object.defineProperty(navigator, 'clipboard', {
            configurable: true,
            value: {
                writeText: async () => {
                    throw new Error('denied');
                },
            },
        });

        render(<Security {...revealed} />);
        const copy = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Copy recovery codes',
        );
        await act(async () => {
            copy?.click();
        });

        expect(host.textContent).toContain('Copy recovery codes');
        expect(host.textContent).not.toContain('Copied');
    });

    it('downloads the visible recovery codes as a named text file', () => {
        const downloads: string[] = [];
        vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:recovery-codes');
        vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
        vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function click(this: HTMLAnchorElement) {
            downloads.push(this.download);
        });

        render(<Security {...revealed} />);
        const download = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Download recovery codes',
        );
        act(() => download?.click());

        expect(downloads).toEqual(['open-deliverability-ada@example.com-2026-12-28.txt']);
    });
});
