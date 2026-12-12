import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';

const page = vi.hoisted(() => ({
    props: {
        name: 'Open Deliverability',
        auth: { user: null as { id: number; name: string; email: string; is_admin: boolean } | null },
    },
    flash: {} as { toast?: string },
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
import Monitors from '../pages/Monitors/Index';
import MonitorShow from '../pages/Monitors/Show';
import SeedList from '../pages/Seeds/List';
import SeedIndex from '../pages/Seeds/Index';
import SeedShow from '../pages/Seeds/Show';
import Welcome from '../pages/Welcome';
import Layout, { pageLayout } from './Layout';

const pages = [
    Welcome,
    Login,
    Register,
    Dashboard,
    Blocklists,
    SeedInboxes,
    Monitors,
    MonitorShow,
    SeedIndex,
    SeedList,
    SeedShow,
];

describe('layout', () => {
    it('shows the guest links, an admin nav, and a toast', () => {
        page.props.auth.user = null;
        page.flash = {};
        expect(renderToStaticMarkup(<Layout>Hi</Layout>)).toContain('Create account');

        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: false };
        expect(renderToStaticMarkup(<Layout>Hi</Layout>)).not.toContain('Block lists');

        page.props.auth.user = { id: 1, name: 'Ada', email: 'ada@example.com', is_admin: true };
        page.flash = { toast: 'Saved.' };
        const html = renderToStaticMarkup(<Layout>Hi</Layout>);
        expect(html).toContain('Block lists');
        expect(html).toContain('Saved.');
        expect(renderToStaticMarkup(pageLayout('Hi'))).toContain('Hi');
        for (const Page of pages) {
            const layout = Page.layout;
            if (layout) expect(renderToStaticMarkup(layout('Hi'))).toContain('Hi');
        }
    });
});
