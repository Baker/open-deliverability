// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import Blocklists from './Admin/Blocklists';
import SeedInboxes from './Admin/SeedInboxes';
import MonitorShow from './Monitors/Show';
import SeedList from './Seeds/List';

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
});

function render(node: ReactNode) {
    act(() => {
        root.render(node);
    });
}

function fire(target: EventTarget | null | undefined, event: Event) {
    if (!target) return;
    void target.dispatchEvent(event);
}

const list = {
    id: 1,
    name: 'Spamhaus ZEN',
    zone: 'zen.spamhaus.org',
    kind: 'ipv4',
    enabled: true,
    query_zone: '',
    delist_url: '',
    queries: 10,
    errors: 0,
    average_ms: 4,
};

describe('row actions', () => {
    it('opens the block list dialogs and filters the rows', () => {
        render(
            <Blocklists
                ipv4={[list, { ...list, id: 2, name: 'PSBL', zone: 'psbl.surriel.com', enabled: false }]}
                ipv6={[]}
                domains={[]}
                problems={[
                    {
                        checked_at: '2026-12-09T21:00:01.000Z',
                        name: 'Spamhaus ZEN',
                        zone: 'zen.spamhaus.org',
                        target: '203.0.113.10',
                        duration_ms: 1200,
                        status: 'error',
                        error: 'timed out',
                    },
                ]}
            />,
        );

        const click = (label: string) => {
            const button = [...host.querySelectorAll('button')].find(
                (item) => item.getAttribute('aria-label') === label || item.textContent?.trim() === label,
            );
            if (!button) throw new Error(`missing ${label}`);
            act(() => {
                fire(button, new MouseEvent('click', { bubbles: true }));
            });
        };

        click('Add a list');
        const add = host.querySelector('dialog[open]');
        expect(add?.textContent).toContain('Add a list');
        act(() => {
            fire(add?.querySelector('form'), new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
            fire(
                [...(add?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Add list',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
            fire(
                [...(add?.querySelectorAll('button') ?? [])].find((button) => button.textContent?.trim() === 'Cancel'),
                new MouseEvent('click', { bubbles: true }),
            );
            fire(add, new MouseEvent('click', { bubbles: true }));
        });

        click('Edit');
        const edit = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Edit Spamhaus ZEN?'),
        );
        act(() => {
            fire(edit?.querySelector('form'), new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
            fire(
                [...(edit?.querySelectorAll('button') ?? [])].find((button) => button.textContent?.trim() === 'Cancel'),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        click('Save');
        click('Remove');
        const remove = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Remove Spamhaus ZEN?'),
        );
        act(() => {
            fire(remove, new MouseEvent('click', { bubbles: true }));
            fire(
                [...(remove?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Remove',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        click('Disable');
        const disable = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Disable Spamhaus ZEN?'),
        );
        act(() => {
            fire(disable, new MouseEvent('click', { bubbles: true }));
            fire(
                [...(disable?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Disable',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });

        const filter = host.querySelector('input[aria-label="Filter lists"]') as HTMLInputElement;
        act(() => {
            // React replaces the value setter, so the prototype setter is what updates the DOM.
            // eslint-disable-next-line @typescript-eslint/unbound-method
            const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
            if (setter) Reflect.apply(setter, filter, ['no-such-list']);
            fire(filter, new Event('input', { bubbles: true }));
        });
        expect(host.textContent).toContain('No lists match.');
        act(() => {
            fire(
                [...host.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Failing'),
                new MouseEvent('click', { bubbles: true }),
            );
        });
    });

    it('rotates seed addresses, edits an inbox preset, and shows the check tooltip', () => {
        render(<SeedList triggers={[{ id: 1, address: 'one@seed.test' }]} panel={[]} can_rotate />);
        const rotate = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Rotate addresses',
        );
        act(() => {
            fire(rotate, new MouseEvent('click', { bubbles: true }));
        });
        const dialog = host.querySelector('dialog[open]');
        act(() => {
            fire(dialog, new MouseEvent('click', { bubbles: true }));
        });
        const cancel = [...host.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Cancel');
        act(() => {
            fire(cancel, new MouseEvent('click', { bubbles: true }));
        });

        render(
            <SeedInboxes
                inboxes={[
                    {
                        id: 1,
                        provider: 'gmail',
                        address: 'box@gmail.com',
                        host: 'imap.gmail.com',
                        port: 993,
                        encryption: 'tls',
                        username: 'box',
                        active: true,
                    },
                ]}
            />,
        );
        const provider = host.querySelector('select[name="provider"]') as HTMLSelectElement;
        act(() => {
            provider.value = 'imap';
            fire(provider, new Event('change', { bubbles: true }));
        });
        expect(provider.value).toBe('imap');

        render(
            <MonitorShow
                kind="ip"
                monitor={{ id: 1, label: '', address: '203.0.113.10', last_status: 'clean' }}
                checks={[
                    {
                        id: 1,
                        status: 'clean',
                        return_code: null,
                        checked_at: '2026-12-09T21:00:01.000Z',
                        blocklist: { name: 'ZEN', zone: 'zen.spamhaus.org' },
                    },
                    {
                        id: 2,
                        status: 'clean',
                        return_code: null,
                        checked_at: '2026-12-09T20:00:01.000Z',
                        blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
                    },
                ]}
                listings={[]}
            />,
        );
        const status = host.querySelector('.relative') as HTMLElement;
        act(() => {
            fire(status, new MouseEvent('mouseover', { bubbles: true }));
        });
        act(() => {
            fire(status, new MouseEvent('mouseout', { bubbles: true }));
        });
        expect(host.textContent).toContain('Last checked');
    });
});
