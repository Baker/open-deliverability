// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const page = vi.hoisted(() => ({
    props: {
        name: 'Open Deliverability',
        auth: { user: null as { id: number; name: string; email: string; is_admin: boolean } | null },
    },
    flash: {} as { toast?: string },
    url: '/',
}));

vi.mock('@inertiajs/react', async () => {
    const actual = await vi.importActual<typeof import('@inertiajs/react')>('@inertiajs/react');
    return {
        ...actual,
        usePage: () => page,
    };
});

import Blocklists from '../pages/Admin/Blocklists';
import SeedInboxes from '../pages/Admin/SeedInboxes';
import Login from '../pages/Auth/Login';
import Register from '../pages/Auth/Register';
import Dashboard from '../pages/Dashboard';
import Groups from '../pages/Groups/Index';
import GroupShow from '../pages/Groups/Show';
import MonitorDomains from '../pages/Monitors/Domains';
import MonitorImportHistory from '../pages/Monitors/ImportHistory';
import MonitorIPs from '../pages/Monitors/IPs';
import MonitorShow from '../pages/Monitors/Show';
import SeedList from '../pages/Seeds/List';
import SeedIndex from '../pages/Seeds/Index';
import SeedShow from '../pages/Seeds/Show';
import Welcome from '../pages/Welcome';
import { watchStoredTheme } from '../theme';
import Layout, { pageLayout } from './Layout';

const pages = [
    Welcome,
    Login,
    Register,
    Dashboard,
    Groups,
    GroupShow,
    Blocklists,
    SeedInboxes,
    MonitorIPs,
    MonitorDomains,
    MonitorImportHistory,
    MonitorShow,
    SeedIndex,
    SeedList,
    SeedShow,
];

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

describe('layout', () => {
    it('shows the guest links, an admin nav, and a toast', () => {
        page.props.auth.user = null;
        page.flash = {};
        page.url = '/';
        const guest = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(guest).toContain('Create account');
        expect(guest).toContain('Log in');
        expect(guest).not.toContain('<aside');
        expect(guest).not.toContain('Menu');
        expect(guest).toMatch(/href="\/"[^>]*>Open Deliverability/);

        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: false };
        const home = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(home).not.toContain('Blocklists');
        expect(home).toMatch(/href="\/dashboard"[^>]*>Open Deliverability/);

        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: true };
        page.flash = { toast: 'Saved.' };
        page.url = '/monitored-ips/4';
        const html = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(html).toContain('Blocklists');
        expect(html).toContain('Saved.');
        expect(html).toMatch(/href="\/dashboard"[^>]*>Open Deliverability/);
        expect(html).not.toMatch(/href="\/"[^>]*>Open Deliverability/);
        expect(html).toMatch(/aria-current="page"[^>]*href="\/monitored-ips"/);
        expect(html).toContain('Domains');
        expect(html).toContain('Groups');
        expect(html).toContain('Import history');
        expect(html).not.toMatch(/aria-current="page"[^>]*href="\/dashboard"/);
        expect(renderToStaticMarkup(pageLayout('Hi'))).toContain('Hi');
        for (const Page of pages) {
            const layout = Page.layout;
            if (layout) expect(renderToStaticMarkup(layout('Hi'))).toContain('Hi');
        }
    });

    it('opens the menu over the page and closes it again', () => {
        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: false };
        page.url = '/groups/2';
        page.flash = {};
        render(<Layout>Hi</Layout>);

        const menu = [...host.querySelectorAll('button')].find((item) => item.textContent?.trim() === 'Menu');
        expect(menu?.getAttribute('aria-expanded')).toBe('false');
        expect(host.querySelector('[aria-label="Close menu"]')).toBeNull();

        act(() => menu?.click());
        expect(menu?.getAttribute('aria-expanded')).toBe('true');
        expect(host.querySelector('[aria-label="Close menu"]')).not.toBeNull();
        expect(host.textContent).toContain('Groups');

        act(() => menu?.click());
        expect(host.querySelector('[aria-label="Close menu"]')).toBeNull();

        act(() => menu?.click());
        const groups = [...host.querySelectorAll('a')].find((item) => item.getAttribute('href') === '/groups');
        expect(groups?.getAttribute('aria-current')).toBe('page');
        act(() => {
            groups?.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, metaKey: true }));
        });
        expect(host.querySelector('[aria-label="Close menu"]')).toBeNull();
    });

    it('expands and collapses the monitors folder', () => {
        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: false };
        page.url = '/dashboard';
        page.flash = {};
        render(<Layout>Hi</Layout>);

        const folder = [...host.querySelectorAll('button')].find((item) => item.textContent?.trim() === 'Monitors');
        expect(folder?.getAttribute('aria-expanded')).toBe('true');
        expect(host.textContent).toContain('IP addresses');
        expect(host.textContent).toContain('Domains');
        expect(host.textContent).toContain('Groups');
        expect(host.textContent).toContain('Import history');

        act(() => folder?.click());
        expect(folder?.getAttribute('aria-expanded')).toBe('false');
        expect(host.textContent).not.toContain('IP addresses');

        act(() => folder?.click());
        expect(folder?.getAttribute('aria-expanded')).toBe('true');
        expect(host.textContent).toContain('IP addresses');
    });

    it('saves a light or dark choice over the system setting', () => {
        page.props.auth.user = null;
        page.url = '/login';
        page.flash = {};
        localStorage.removeItem('theme');
        document.documentElement.className = '';
        const matchMedia = window.matchMedia;
        window.matchMedia = vi.fn().mockImplementation((query: string) => ({
            matches: query === '(prefers-color-scheme: dark)',
            media: query,
            addEventListener() {},
            removeEventListener() {},
            addListener() {},
            removeListener() {},
            dispatchEvent() {
                return false;
            },
            onchange: null,
        }));

        try {
            render(<Layout>Hi</Layout>);
            expect(document.documentElement.className).toBe('');

            const toggle = [...host.querySelectorAll('button')].find((item) =>
                item.textContent?.includes('Light mode'),
            );
            act(() => toggle?.click());
            expect(localStorage.getItem('theme')).toBe('light');
            expect(document.documentElement.classList.contains('light')).toBe(true);
            expect(document.documentElement.classList.contains('dark')).toBe(false);

            act(() => toggle?.click());
            expect(localStorage.getItem('theme')).toBe('dark');
            expect(document.documentElement.classList.contains('dark')).toBe(true);
            expect(document.documentElement.classList.contains('light')).toBe(false);
        } finally {
            localStorage.removeItem('theme');
            document.documentElement.className = '';
            window.matchMedia = matchMedia;
        }
    });

    it('follows a theme saved in another tab', () => {
        const stop = watchStoredTheme();
        try {
            document.documentElement.className = 'dark';
            localStorage.setItem('theme', 'light');
            act(() => {
                window.dispatchEvent(new StorageEvent('storage', { key: 'theme', newValue: 'light' }));
            });
            expect(document.documentElement.classList.contains('light')).toBe(true);
            expect(document.documentElement.classList.contains('dark')).toBe(false);

            localStorage.removeItem('theme');
            act(() => {
                window.dispatchEvent(new StorageEvent('storage', { key: 'theme', newValue: null }));
            });
            expect(document.documentElement.className).toBe('');
        } finally {
            stop();
            localStorage.removeItem('theme');
            document.documentElement.className = '';
        }
    });
});
