// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { Time } from './TimeCell';

const format = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });

function text(value: string): string {
    return renderToStaticMarkup(<Time value={value} />);
}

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

function render(node: ReactNode) {
    act(() => {
        root.render(node);
    });
}

function place(node: HTMLElement, box: { left: number; top: number; width: number; height: number }) {
    node.getBoundingClientRect = () =>
        ({
            x: box.left,
            y: box.top,
            left: box.left,
            top: box.top,
            right: box.left + box.width,
            bottom: box.top + box.height,
            width: box.width,
            height: box.height,
            toJSON() {
                return {};
            },
        }) as DOMRect;
}

describe('relative time', () => {
    it('rounds an hour and a half up to two hours', () => {
        const value = new Date(Date.now() - 90 * 60 * 1000).toISOString();
        expect(text(value)).toContain(format.format(-2, 'hour'));
    });

    it('counts eleven days in days', () => {
        const date = new Date();
        date.setDate(date.getDate() - 11);
        date.setHours(12, 0, 0, 0);
        expect(text(date.toISOString())).toContain(format.format(-11, 'day'));
    });

    it('keeps a thirty day span inside one month in days', () => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date(2026, 0, 31, 15, 0, 0));
        const value = new Date(2026, 0, 1, 12, 0, 0).toISOString();
        const html = text(value);
        expect(html).toContain(format.format(-30, 'day'));
        expect(html).not.toContain(format.format(0, 'month'));
    });

    it('calls a full month a month', () => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date(2026, 11, 12, 15, 0, 0));
        const value = new Date(2026, 10, 12, 12, 0, 0).toISOString();
        expect(text(value)).toContain(format.format(-1, 'month'));
    });

    it('leaves out a time it cannot read', () => {
        expect(text('not-a-date')).toBe('');
    });

    it('uses seconds, minutes, and years at their own scale', () => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date(2026, 11, 12, 15, 0, 0));
        expect(text(new Date(2026, 11, 12, 14, 59, 40).toISOString())).toContain(format.format(-20, 'second'));
        expect(text(new Date(2026, 11, 12, 14, 50, 0).toISOString())).toContain(format.format(-10, 'minute'));
        expect(text(new Date(2024, 11, 12, 15, 0, 0).toISOString())).toContain(format.format(-2, 'year'));
        expect(text(new Date(2026, 8, 20, 12, 0, 0).toISOString())).toContain(format.format(-2, 'month'));
        expect(text(new Date(2027, 1, 5, 12, 0, 0).toISOString())).toContain(format.format(1, 'month'));
    });

    it('shows the full time under the label and above it when the label is near the bottom', () => {
        render(<Time value="2026-12-12T15:00:00.000Z" />);
        const label = host.querySelector('span');
        if (!(label instanceof HTMLElement)) throw new Error('missing time');
        Object.defineProperty(window, 'innerWidth', { configurable: true, value: 800 });
        Object.defineProperty(window, 'innerHeight', { configurable: true, value: 800 });
        place(label, { left: 20, top: 100, width: 80, height: 20 });
        act(() => {
            label.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
        });
        const shown = () => {
            const node = host.querySelector('[role="tooltip"]');
            if (!(node instanceof HTMLElement)) throw new Error('missing tooltip');
            return node;
        };
        const tip = shown();
        expect(tip.textContent).toBe(new Date('2026-12-12T15:00:00.000Z').toLocaleString());
        expect(tip.style.getPropertyValue('--tip-x')).toBe('20px');
        expect(tip.style.getPropertyValue('--tip-y')).toBe('128px');

        Object.defineProperty(window, 'innerHeight', { configurable: true, value: 100 });
        place(label, { left: 20, top: 70, width: 80, height: 16 });
        act(() => {
            label.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
        });
        expect(shown().style.getPropertyValue('--tip-y')).toBe('26px');

        Object.defineProperty(window, 'innerWidth', { configurable: true, value: 400 });
        Object.defineProperty(window, 'innerHeight', { configurable: true, value: 800 });
        place(label, { left: 380, top: 10, width: 80, height: 16 });
        act(() => {
            label.dispatchEvent(new MouseEvent('mouseover', { bubbles: true }));
        });
        expect(shown().style.getPropertyValue('--tip-x')).toBe('152px');

        act(() => {
            label.dispatchEvent(new MouseEvent('mouseout', { bubbles: true }));
        });
        expect(host.querySelector('[role="tooltip"]')).toBeNull();
    });
});
