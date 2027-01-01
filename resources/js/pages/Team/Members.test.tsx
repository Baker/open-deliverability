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

import Members from './Members';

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

const members = [{ id: 1, display_name: 'Ada - Lovelace', email: 'ada@example.com', role: 'owner', two_factor: false }];
const invitations = [
    {
        id: 9,
        email: 'pat@example.com',
        role: 'member',
        expires_label: 'Expires in 7 days',
    },
];

describe('members', () => {
    it('opens and closes the invite dialog', () => {
        render(
            <Members
                team={{ id: 1, name: 'Northwind', role: 'owner' }}
                members={members}
                invitations={invitations}
                can_manage
            />,
        );

        const invite = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Invite Member',
        );
        act(() => invite?.click());
        const dialog = [...host.querySelectorAll('dialog')].find((item) =>
            item.textContent?.includes('Send invitation'),
        );
        expect(dialog?.hasAttribute('open')).toBe(true);
        expect(dialog?.textContent).toContain('Invite Member');

        const cancel = [...(dialog?.querySelectorAll('button') ?? [])].find(
            (button) => button.textContent?.trim() === 'Cancel',
        );
        act(() => cancel?.click());
        expect(dialog?.hasAttribute('open')).toBe(false);

        act(() => invite?.click());
        expect(dialog?.hasAttribute('open')).toBe(true);
        act(() => {
            dialog?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
        });
        expect(dialog?.hasAttribute('open')).toBe(false);
    });

    it('opens the remove and cancel-invitation dialogs', () => {
        render(
            <Members
                team={{ id: 1, name: 'Northwind', role: 'owner' }}
                members={members}
                invitations={invitations}
                can_manage
            />,
        );

        const remove = [...host.querySelectorAll('button')].find(
            (button) => button.getAttribute('aria-label') === 'Remove Ada - Lovelace',
        );
        act(() => remove?.click());
        const removeDialog = [...host.querySelectorAll('dialog')].find((item) =>
            item.textContent?.includes('Remove Ada - Lovelace?'),
        );
        expect(removeDialog?.hasAttribute('open')).toBe(true);
        const keep = [...(removeDialog?.querySelectorAll('button') ?? [])].find(
            (button) => button.textContent?.trim() === 'Cancel',
        );
        act(() => keep?.click());
        expect(removeDialog?.hasAttribute('open')).toBe(false);

        const cancelInvite = [...host.querySelectorAll('button')].find(
            (button) => button.getAttribute('aria-label') === 'Cancel invitation for pat@example.com',
        );
        act(() => cancelInvite?.click());
        const inviteDialog = [...host.querySelectorAll('dialog')].find((item) =>
            item.textContent?.includes('Cancel invitation for pat@example.com?'),
        );
        expect(inviteDialog?.hasAttribute('open')).toBe(true);
        const dismiss = [...(inviteDialog?.querySelectorAll('button') ?? [])].find(
            (button) => button.textContent?.trim() === 'Cancel',
        );
        act(() => dismiss?.click());
        expect(inviteDialog?.hasAttribute('open')).toBe(false);
    });

    it('shows whether each member has two-factor authentication', () => {
        render(
            <Members
                team={{ id: 1, name: 'Northwind', role: 'owner' }}
                members={[
                    {
                        id: 1,
                        display_name: 'Ada - Lovelace',
                        email: 'ada@example.com',
                        role: 'owner',
                        two_factor: true,
                    },
                    {
                        id: 2,
                        display_name: 'Grace - Hopper',
                        email: 'grace@example.com',
                        role: 'member',
                        two_factor: false,
                    },
                ]}
                invitations={[]}
                can_manage
            />,
        );

        expect(host.querySelector('[aria-label="Two-factor authentication on"]')).not.toBeNull();
        expect(host.querySelector('[aria-label="Two-factor authentication off"]')).not.toBeNull();
    });
});
