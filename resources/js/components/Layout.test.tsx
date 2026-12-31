// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const page = vi.hoisted(() => ({
    props: {
        name: 'Open Deliverability',
        status: undefined as unknown,
        auth: {
            user: null as {
                id: number;
                name: string;
                first_name: string | null;
                last_name: string | null;
                display_name: string;
                email: string;
                is_admin: boolean;
            } | null,
            team: null as { id: number; name: string; role: string } | null,
            teams: [] as { id: number; name: string; role: string }[],
        },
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
import ConfirmPassword from '../pages/Auth/ConfirmPassword';
import ForgotPassword from '../pages/Auth/ForgotPassword';
import Login from '../pages/Auth/Login';
import Register from '../pages/Auth/Register';
import ResetPassword from '../pages/Auth/ResetPassword';
import TwoFactorChallenge from '../pages/Auth/TwoFactorChallenge';
import Dashboard from '../pages/Dashboard';
import VerifyEmail from '../pages/Auth/VerifyEmail';
import Security from '../pages/User/Security';
import Settings from '../pages/User/Settings';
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
    ForgotPassword,
    ResetPassword,
    ConfirmPassword,
    TwoFactorChallenge,
    Dashboard,
    VerifyEmail,
    Settings,
    Security,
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
    page.props.auth.team = null;
    page.props.auth.teams = [];
    page.props.status = undefined;
});

afterEach(() => {
    act(() => root.unmount());
    host.remove();
});

function account(
    overrides: Partial<{
        id: number;
        name: string;
        first_name: string | null;
        last_name: string | null;
        display_name: string;
        email: string;
        is_admin: boolean;
    }> = {},
) {
    return {
        id: 1,
        name: 'Ada Lovelace',
        first_name: 'Ada',
        last_name: 'Lovelace',
        display_name: 'Ada - Lovelace',
        email: 'ada@example.com',
        is_admin: false,
        ...overrides,
    };
}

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

        page.props.auth.user = account({ display_name: 'ada@example.com' });
        const home = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(home).not.toContain('Blocklists');
        expect(home).toMatch(/href="\/dashboard"[^>]*>Open Deliverability/);
        expect(home).not.toContain('>Settings<');

        page.props.auth.user = account({ is_admin: true, display_name: 'Ada - Lovelace' });
        page.props.auth.team = { id: 1, name: 'Regular', role: 'owner' };
        page.flash = { toast: 'Saved.' };
        page.url = '/monitored-ips/4';
        const html = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(html).toContain('Blocklists');
        expect(html).toContain('Team');
        expect(html).toContain('Members');
        expect(html).toContain('Saved.');
        expect(html).toContain('role="status"');
        expect(html).not.toContain('mb-6 rounded-md border border-emerald-200');
        render(<Layout>Hi</Layout>);
        expect(host.querySelector('[role="status"]')?.textContent).toContain('Saved.');
        const dismiss = host.querySelector('button[aria-label="Dismiss"]');
        act(() => {
            if (dismiss instanceof HTMLButtonElement) dismiss.click();
        });
        expect(host.querySelector('[role="status"]')).toBeNull();
        expect(html).toMatch(/href="\/dashboard"[^>]*>Open Deliverability/);
        expect(html).not.toMatch(/href="\/"[^>]*>Open Deliverability/);
        expect(html).toMatch(/aria-current="page"[^>]*href="\/monitored-ips"/);
        expect(html).toContain('Domains');
        expect(html).toContain('Groups');
        expect(html).toContain('Import history');
        expect(html).toContain('Ada - Lovelace');
        expect(html).not.toContain('>Settings<');
        expect(html).not.toMatch(/aria-current="page"[^>]*href="\/dashboard"/);
        expect(renderToStaticMarkup(pageLayout('Hi'))).toContain('Hi');
        for (const Page of pages) {
            const layout = Page.layout;
            if (layout) expect(renderToStaticMarkup(layout('Hi'))).toContain('Hi');
        }
    });

    it('shows a session status as a toast on the login page', () => {
        page.props.auth.user = null;
        page.props.status = 'The page expired. Please try again.';
        page.flash = {};
        page.url = '/login';
        const html = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(html).toContain('The page expired. Please try again.');
        expect(html).toContain('role="status"');
        page.props.status = undefined;
    });

    it('opens the menu over the page and closes it again', () => {
        page.props.auth.user = account();
        page.props.auth.team = { id: 1, name: 'Regular', role: 'owner' };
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
        page.props.auth.user = account();
        page.props.auth.team = { id: 1, name: 'Regular', role: 'owner' };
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

    it('hides monitor links until the account has a current team', () => {
        page.props.auth.user = account();
        page.props.auth.team = null;
        page.url = '/team';
        page.flash = {};
        const html = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(html).toContain('Team');
        expect(html).not.toContain('Members');
        expect(html).not.toContain('IP addresses');
        expect(html).not.toContain('Seed tests');
    });

    it('puts the team folder below seed tests and expands it on team pages', () => {
        page.props.auth.user = account();
        page.props.auth.team = { id: 1, name: 'Regular', role: 'owner' };
        page.url = '/dashboard';
        page.flash = {};
        render(<Layout>Hi</Layout>);

        const nav = host.querySelector('nav');
        const labels = [...(nav?.querySelectorAll('a, button') ?? [])]
            .map((item) => item.textContent?.replace(/\s+/g, ' ').trim())
            .filter((item) => item && item !== 'Regular - User');
        expect(labels.indexOf('Seed tests')).toBeGreaterThan(-1);
        expect(labels.indexOf('Team')).toBeGreaterThan(labels.indexOf('Seed tests'));
        expect(labels.indexOf('Members')).toBeGreaterThan(labels.indexOf('Team'));

        const folder = [...host.querySelectorAll('button')].find((item) => item.textContent?.trim() === 'Team');
        expect(folder?.getAttribute('aria-expanded')).toBe('true');
        expect(host.querySelector('a[href="/team"]')?.textContent).toBe('Overview');
        expect(host.querySelector('a[href="/team/members"]')?.textContent).toBe('Members');

        act(() => folder?.click());
        expect(folder?.getAttribute('aria-expanded')).toBe('false');
        expect(host.querySelector('a[href="/team/members"]')).toBeNull();

        page.url = '/team/members';
        render(<Layout>Hi</Layout>);
        expect(host.querySelector('a[href="/team/members"]')?.getAttribute('aria-current')).toBe('page');
        expect(host.querySelector('a[href="/team"]')?.getAttribute('aria-current')).toBeNull();
    });

    it('opens the account menu with settings, theme, and log out', () => {
        page.props.auth.user = account({ display_name: 'Ada - Lovelace' });
        page.url = '/dashboard';
        page.flash = {};
        render(<Layout>Hi</Layout>);

        const trigger = [...host.querySelectorAll('button')].find(
            (item) => item.textContent?.trim() === 'Ada - Lovelace',
        );
        expect(trigger?.getAttribute('aria-expanded')).toBe('false');
        expect(host.querySelector('[role="menu"]')).toBeNull();

        act(() => trigger?.click());
        expect(trigger?.getAttribute('aria-expanded')).toBe('true');
        const menu = host.querySelector('[role="menu"]');
        expect(menu?.textContent).toContain('Settings');
        expect(menu?.textContent).toContain('Team');
        expect(menu?.querySelector('a[href="/user/teams"]')?.textContent).toBe('Team');
        expect(menu?.textContent).toMatch(/Light mode|Dark mode/);
        expect(menu?.textContent).toContain('Log out');
        const items = [...(menu?.querySelectorAll('[role="menuitem"], button') ?? [])].map((item) =>
            item.textContent?.replace(/\s+/g, ' ').trim(),
        );
        expect(items[0]).toBe('Settings');
        expect(items.at(-1)).toBe('Log out');

        act(() => {
            document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
        });
        expect(host.querySelector('[role="menu"]')).toBeNull();
    });

    it('keeps the team switcher in the account menu until the switch submits', () => {
        page.props.auth.user = account({ display_name: 'Ada - Lovelace' });
        page.props.auth.team = { id: 1, name: 'Regular', role: 'owner' };
        page.props.auth.teams = [
            { id: 1, name: 'Regular', role: 'owner' },
            { id: 2, name: 'Admin', role: 'member' },
        ];
        page.url = '/dashboard';
        page.flash = {};
        render(<Layout>Hi</Layout>);

        const trigger = [...host.querySelectorAll('button')].find(
            (item) => item.textContent?.trim() === 'Ada - Lovelace',
        );
        act(() => trigger?.click());
        const switcher = [...host.querySelectorAll('[role="menuitem"]')].find(
            (item) => item.textContent?.trim() === 'Switch to Admin',
        );
        expect(switcher).toBeTruthy();
        expect(switcher?.closest('form')?.getAttribute('action')).toBe('/teams/2/switch');
        expect(host.querySelector('[role="menu"]')?.textContent).toContain('Switch to Admin');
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
            page.props.auth.user = null;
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
