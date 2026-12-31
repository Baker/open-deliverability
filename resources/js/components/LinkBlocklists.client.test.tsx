// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const poll = vi.hoisted(() => ({
    start: vi.fn(),
    stop: vi.fn(),
}));

vi.mock('@inertiajs/react', async () => {
    const actual = await vi.importActual<typeof import('@inertiajs/react')>('@inertiajs/react');
    return {
        ...actual,
        usePoll: () => ({ start: poll.start, stop: poll.stop }),
    };
});

import { LinkBlocklistsPanel } from './LinkBlocklists';

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
    poll.start.mockClear();
    poll.stop.mockClear();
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

describe('LinkBlocklistsPanel polling', () => {
    it('starts poll while pending and stops when not', () => {
        render(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [], reload_hint: true }} />,
        );
        expect(poll.start).toHaveBeenCalled();

        render(<LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'ready', hosts: [] }} />);
        expect(poll.stop).toHaveBeenCalled();
    });

    it('polls while a stale pending scan is reloadable', () => {
        poll.start.mockClear();
        render(
            <LinkBlocklistsPanel
                linkBlocklists={{ recorded: true, state: 'pending_stale', reload_hint: true, hosts: [] }}
            />,
        );
        expect(poll.start).toHaveBeenCalled();
    });

    it('stops polling on unmount after a pending reload', () => {
        poll.stop.mockClear();
        render(
            <LinkBlocklistsPanel linkBlocklists={{ recorded: true, state: 'pending', hosts: [], reload_hint: true }} />,
        );
        act(() => root.unmount());
        expect(poll.stop).toHaveBeenCalled();
    });
});
