// @vitest-environment happy-dom

import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import Toast, { notice, toastMs } from './Toast';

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
    vi.useRealTimers();
});

describe('toast', () => {
    it('shows a status message and can be dismissed', () => {
        const html = renderToStaticMarkup(<Toast message="Role saved." />);
        expect(html).toContain('Role saved.');
        expect(html).toContain('role="status"');
        expect(html).toContain('aria-label="Dismiss"');

        act(() => {
            root.render(<Toast message="Role saved." />);
        });
        expect(host.textContent).toContain('Role saved.');
        const dismiss = host.querySelector('button[aria-label="Dismiss"]');
        act(() => {
            if (dismiss instanceof HTMLButtonElement) dismiss.click();
        });
        expect(host.textContent).not.toContain('Role saved.');
    });

    it('hides itself after a few seconds', () => {
        vi.useFakeTimers();
        act(() => {
            root.render(<Toast message="IP added." />);
        });
        expect(host.textContent).toContain('IP added.');
        act(() => {
            vi.advanceTimersByTime(toastMs);
        });
        expect(host.textContent).not.toContain('IP added.');
    });

    it('prefers a flash toast over a session status', () => {
        expect(notice({ toast: 'Role saved.' }, 'The page expired. Please try again.')).toBe('Role saved.');
        expect(notice({}, 'The page expired. Please try again.')).toBe('The page expired. Please try again.');
        expect(notice({ toast: '' }, '')).toBeNull();
        expect(notice(undefined, undefined)).toBeNull();
        expect(notice({ toast: 1 }, 2)).toBeNull();
    });
});
