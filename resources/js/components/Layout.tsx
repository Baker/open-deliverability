import { ChevronRightIcon, MoonIcon, SunIcon } from '@heroicons/react/16/solid';
import { Form, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState, type ReactNode } from 'react';

import { toggleTheme } from '../theme';
import { dividerClass, ghostButtonClass, iconClass, popoverClass, primaryButtonClass } from '../ui';
import Toast, { notice } from './Toast';

type User = {
    id: number;
    name: string;
    first_name: string | null;
    last_name: string | null;
    display_name: string;
    email: string;
    is_admin: boolean;
};

type Team = {
    id: number;
    name: string;
    role: string;
};

type Shared = {
    name: string;
    status?: unknown;
    auth: { user: User | null; team?: Team | null; teams?: Team[] };
};

export default function Layout({ children }: { children: ReactNode }) {
    const page = usePage<Shared>();
    const { name, auth, status } = page.props;
    const url = page.url;
    const toast = notice(page.flash, status);
    const user = auth.user;
    const team = auth.team ?? null;
    const teams = auth.teams ?? [];
    const [menuOpen, setMenuOpen] = useState(false);
    const [visit, setVisit] = useState(0);
    const closeMenu = () => setMenuOpen(false);
    useEffect(() => {
        const id = (url.split('#')[1] || window.location.hash.slice(1)).split('?')[0];
        if (!id) return;
        document.getElementById(id)?.scrollIntoView();
    }, [url]);
    useEffect(() => {
        const stop = router.on('success', () => setVisit((current) => current + 1));
        return () => stop();
    }, []);

    if (!user || isMarketing(url)) {
        return (
            <div className="isolate flex h-dvh flex-col bg-stone-50 text-stone-900 dark:bg-stone-950 dark:text-stone-100">
                <PublicHeader name={name} user={user} />
                <div className="flex-1 overflow-y-auto">
                    <div className="flex min-h-full flex-col">
                        <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-8 sm:px-6 sm:py-10">{children}</main>
                        <Footer />
                    </div>
                </div>
                {toast && <Toast key={visit} message={toast} />}
            </div>
        );
    }

    return (
        <div className="isolate flex h-dvh bg-stone-50 text-stone-900 dark:bg-stone-950 dark:text-stone-100">
            <aside
                className={`hidden h-full w-56 shrink-0 flex-col border-r bg-white md:flex dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5 ${dividerClass}`}
            >
                <Link href="/dashboard" className="px-6 pt-6 pb-2 font-serif text-xl tracking-tight">
                    {name}
                </Link>
                <Navigation user={user} team={team} teams={teams} url={url} onNavigate={closeMenu} />
            </aside>
            <div className="flex min-h-0 min-w-0 flex-1 flex-col">
                <header
                    className={`z-50 flex items-center justify-between border-b bg-white px-4 py-3 md:hidden dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5 ${dividerClass}`}
                >
                    <Link href="/dashboard" onClick={closeMenu} className="font-serif text-xl tracking-tight">
                        {name}
                    </Link>
                    <div className="flex items-center gap-1">
                        <ThemeToggle compact />
                        <button
                            type="button"
                            className={ghostButtonClass}
                            aria-expanded={menuOpen}
                            onClick={() => setMenuOpen((open) => !open)}
                        >
                            Menu
                        </button>
                    </div>
                </header>
                <div className="relative flex min-h-0 flex-1 flex-col">
                    {menuOpen && (
                        <div className="absolute inset-0 z-40 md:hidden">
                            <button
                                type="button"
                                aria-label="Close menu"
                                className="absolute inset-0 bg-stone-900/30 dark:bg-black/50"
                                onClick={closeMenu}
                            />
                            <div
                                className={`relative flex h-full w-56 flex-col border-r bg-white dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5 ${dividerClass}`}
                            >
                                <Navigation user={user} team={team} teams={teams} url={url} onNavigate={closeMenu} />
                            </div>
                        </div>
                    )}
                    <div className="flex-1 overflow-y-auto">
                        <div className="flex min-h-full flex-col">
                            <main className="mx-auto w-full max-w-5xl flex-1 px-4 py-8 sm:px-6 sm:py-10">{children}</main>
                            <Footer />
                        </div>
                    </div>
                </div>
            </div>
            {toast && <Toast key={visit} message={toast} />}
        </div>
    );
}

export function pageLayout(page: ReactNode) {
    return <Layout>{page}</Layout>;
}

function isMarketing(url: string) {
    const path = pathOf(url);
    return path === '/' || path === '/login' || path === '/register' || path === '/two-factor-challenge';
}

function PublicHeader({ name, user }: { name: string; user: User | null }) {
    return (
        <header className="flex items-center justify-between gap-3 px-4 py-4 sm:px-6">
            <Link
                href={user ? '/dashboard' : '/'}
                className="min-w-0 truncate font-serif text-lg tracking-tight sm:text-xl"
            >
                {name}
            </Link>
            <div className="flex shrink-0 items-center gap-1 sm:gap-2">
                {user ? (
                    <Link
                        href="/dashboard"
                        className={ghostButtonClass}
                    >
                        Dashboard
                    </Link>
                ) : (
                    <>
                        <Link
                            href="/login"
                            className={`${ghostButtonClass} text-stone-600 dark:text-stone-300`}
                        >
                            Log in
                        </Link>
                        <Link href="/register" className={primaryButtonClass}>
                            Create account
                        </Link>
                    </>
                )}
                <ThemeToggle compact />
            </div>
        </header>
    );
}

function Footer() {
    return (
        <footer className={`border-t ${dividerClass}`}>
            <p className="mx-auto max-w-5xl px-4 py-6 text-xs text-stone-500 sm:px-6 dark:text-stone-400">
                © 2026{' '}
                <a href="https://baker-assets.com/" className="hover:text-stone-800 dark:hover:text-stone-200">
                    Baker Assets LLC
                </a>
            </p>
        </footer>
    );
}

function Navigation({
    user,
    team,
    teams,
    url,
    onNavigate,
}: {
    user: User;
    team: Team | null;
    teams: Team[];
    url: string;
    onNavigate: () => void;
}) {
    return (
        <nav className="flex min-h-0 flex-1 flex-col px-3 pb-4 text-sm">
            <div className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto">
                <NavLink href="/dashboard" url={url} onNavigate={onNavigate}>
                    Dashboard
                </NavLink>
                {team && (
                    <>
                        <Folder key={inMonitors(url) ? url : 'outside'} label="Monitors">
                            <NavLink href="/monitored-ips" url={url} onNavigate={onNavigate}>
                                IP addresses
                            </NavLink>
                            <NavLink href="/monitored-domains" url={url} onNavigate={onNavigate}>
                                Domains
                            </NavLink>
                            <NavLink href="/groups" url={url} onNavigate={onNavigate}>
                                Groups
                            </NavLink>
                            <NavLink href="/imports" url={url} onNavigate={onNavigate}>
                                Import history
                            </NavLink>
                        </Folder>
                        <NavLink href="/seed-tests" url={url} onNavigate={onNavigate}>
                            Seed tests
                        </NavLink>
                    </>
                )}
                <Folder key={inTeam(url) ? url : 'team-outside'} label="Team">
                    <NavLink href="/team" url={url} onNavigate={onNavigate}>
                        Overview
                    </NavLink>
                    {team && (
                        <NavLink href="/team/members" url={url} onNavigate={onNavigate}>
                            Members
                        </NavLink>
                    )}
                </Folder>
                {user.is_admin && (
                    <>
                        <p className="px-3 pt-4 pb-1 text-xs text-stone-500 dark:text-stone-400">Admin</p>
                        <NavLink href="/admin/blocklists" url={url} onNavigate={onNavigate}>
                            Blocklists
                        </NavLink>
                        <NavLink href="/admin/seed-inboxes" url={url} onNavigate={onNavigate}>
                            Inboxes
                        </NavLink>
                    </>
                )}
            </div>
            <div className="shrink-0 pt-4">
                {team && <p className="truncate px-3 pb-1 text-xs text-stone-500 dark:text-stone-400">{team.name}</p>}
                <AccountMenu user={user} team={team} teams={teams} url={url} onNavigate={onNavigate} />
            </div>
        </nav>
    );
}

function Folder({ label, children }: { label: string; children: ReactNode }) {
    const [override, setOverride] = useState<boolean | null>(null);
    const open = override ?? true;

    return (
        <div>
            <button
                type="button"
                aria-expanded={open}
                onClick={() => setOverride(!open)}
                className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-left hover:bg-stone-100 dark:hover:bg-stone-800"
            >
                <Chevron open={open} />
                {label}
            </button>
            {open && (
                <div className={`ml-4 flex flex-col gap-1 border-l pl-2 ${dividerClass}`}>
                    {children}
                </div>
            )}
        </div>
    );
}

function Chevron({ open }: { open: boolean }) {
    return (
        <ChevronRightIcon
            aria-hidden="true"
            className={`${iconClass} fill-stone-400 dark:fill-stone-500 ${open ? 'rotate-90' : ''}`}
        />
    );
}

function NavLink({
    href,
    url,
    onNavigate,
    children,
}: {
    href: string;
    url: string;
    onNavigate: () => void;
    children: ReactNode;
}) {
    const active = current(url, href);

    return (
        <Link
            href={href}
            onClick={onNavigate}
            aria-current={active ? 'page' : undefined}
            className={`rounded-md px-3 py-2 ${active ? 'bg-stone-100 font-medium dark:bg-stone-800' : 'hover:bg-stone-100 dark:hover:bg-stone-800'}`}
        >
            {children}
        </Link>
    );
}

function AccountMenu({
    user,
    team,
    teams,
    url,
    onNavigate,
}: {
    user: User;
    team: Team | null;
    teams: Team[];
    url: string;
    onNavigate: () => void;
}) {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;
        const close = (event: MouseEvent) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setOpen(false);
        };
        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', onKey);
        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    return (
        <div ref={root} className="relative">
            {open && (
                <div
                    role="menu"
                    className={`absolute right-0 bottom-full left-0 z-50 mb-2 flex flex-col gap-1 ${popoverClass}`}
                >
                    <Link
                        href="/user/settings"
                        role="menuitem"
                        aria-current={current(url, '/user/settings') ? 'page' : undefined}
                        onClick={() => {
                            setOpen(false);
                            onNavigate();
                        }}
                        className={`rounded-md px-3 py-2 ${current(url, '/user/settings') ? 'bg-stone-100 dark:bg-stone-800' : 'hover:bg-stone-100 dark:hover:bg-stone-800'}`}
                    >
                        Settings
                    </Link>
                    <Link
                        href="/user/teams"
                        role="menuitem"
                        aria-current={current(url, '/user/teams') ? 'page' : undefined}
                        onClick={() => {
                            setOpen(false);
                            onNavigate();
                        }}
                        className={`rounded-md px-3 py-2 ${current(url, '/user/teams') ? 'bg-stone-100 dark:bg-stone-800' : 'hover:bg-stone-100 dark:hover:bg-stone-800'}`}
                    >
                        Team
                    </Link>
                    {teams.length > 1 &&
                        teams
                            .filter((item) => item.id !== team?.id)
                            .map((item) => (
                                <Form key={item.id} action={`/teams/${item.id}/switch`} method="post">
                                    <button
                                        type="submit"
                                        role="menuitem"
                                        onClick={onNavigate}
                                        className="w-full rounded-md px-3 py-2 text-left hover:bg-stone-100 dark:hover:bg-stone-800"
                                    >
                                        Switch to {item.name}
                                    </button>
                                </Form>
                            ))}
                    <ThemeToggle />
                    <div className={`border-t pt-1 ${dividerClass}`}>
                        <Form action="/logout" method="post">
                            <button
                                type="submit"
                                role="menuitem"
                                onClick={onNavigate}
                                className="w-full rounded-md px-3 py-2 text-left text-stone-500 hover:bg-stone-100 hover:text-stone-800 dark:text-stone-400 dark:hover:bg-stone-800 dark:hover:text-stone-200"
                            >
                                Log out
                            </button>
                        </Form>
                    </div>
                </div>
            )}
            <button
                type="button"
                aria-expanded={open}
                aria-haspopup="menu"
                onClick={() => setOpen((value) => !value)}
                className="flex w-full min-w-0 items-center rounded-md px-3 py-2 text-left hover:bg-stone-100 dark:hover:bg-stone-800"
            >
                <span className="truncate">{user.display_name}</span>
            </button>
        </div>
    );
}

function ThemeToggle({ compact = false }: { compact?: boolean }) {
    return (
        <button
            type="button"
            onClick={toggleTheme}
            className={
                compact
                    ? 'inline-flex items-center justify-center rounded-md p-1.5 text-stone-500 hover:bg-stone-100 dark:text-stone-400 dark:hover:bg-stone-800'
                    : 'flex w-full items-center gap-2 rounded-md px-3 py-2 text-left text-stone-500 hover:bg-stone-100 hover:text-stone-800 dark:text-stone-400 dark:hover:bg-stone-800 dark:hover:text-stone-200'
            }
        >
            <SunIcon aria-hidden="true" className={`hidden ${iconClass} dark:inline`} />
            <MoonIcon aria-hidden="true" className={`inline ${iconClass} dark:hidden`} />
            <span className={compact ? 'sr-only' : undefined}>
                <span className="dark:hidden">Dark mode</span>
                <span className="hidden dark:inline">Light mode</span>
            </span>
        </button>
    );
}

function inMonitors(url: string) {
    const path = pathOf(url);
    return (
        path === '/monitored-ips' ||
        path.startsWith('/monitored-ips/') ||
        path === '/monitored-domains' ||
        path.startsWith('/monitored-domains/') ||
        path === '/groups' ||
        path.startsWith('/groups/') ||
        path === '/imports'
    );
}

function inTeam(url: string) {
    const path = pathOf(url);
    return path === '/team' || path.startsWith('/team/');
}

function current(url: string, href: string) {
    const path = pathOf(url);
    if (href === '/dashboard') return path === '/dashboard';
    if (href === '/user/settings') return path === '/user/settings' || path === '/user/security';
    if (href === '/user/teams') return path === '/user/teams';
    if (href === '/team') return path === '/team';
    return path === href || path.startsWith(`${href}/`);
}

function pathOf(url: string) {
    return url.split(/[?#]/)[0] || '/';
}
