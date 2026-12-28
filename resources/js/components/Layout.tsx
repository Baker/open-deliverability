import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState, type ReactNode } from 'react';

import { toggleTheme } from '../theme';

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
    auth: { user: User | null; team?: Team | null; teams?: Team[] };
};

export default function Layout({ children }: { children: ReactNode }) {
    const page = usePage<Shared>();
    const { name, auth } = page.props;
    const flash = page.flash as { toast?: string } | undefined;
    const url = page.url;
    const user = auth.user;
    const team = auth.team ?? null;
    const teams = auth.teams ?? [];
    const [menuOpen, setMenuOpen] = useState(false);
    const closeMenu = () => setMenuOpen(false);
    useEffect(() => {
        const id = (url.split('#')[1] || window.location.hash.slice(1)).split('?')[0];
        if (!id) return;
        document.getElementById(id)?.scrollIntoView();
    }, [url]);

    if (!user || isMarketing(url)) {
        return (
            <div className="flex h-dvh flex-col bg-stone-50 text-stone-900 dark:bg-stone-950 dark:text-stone-100">
                <PublicHeader name={name} user={user} />
                <div className="flex-1 overflow-y-auto">
                    <div className="flex min-h-full flex-col">
                        <main className="mx-auto w-full max-w-5xl flex-1 px-6 py-10">
                            {typeof flash?.toast === 'string' && (
                                <p className="mb-6 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950 dark:text-emerald-200">
                                    {flash.toast}
                                </p>
                            )}
                            {children}
                        </main>
                        <Footer />
                    </div>
                </div>
            </div>
        );
    }

    return (
        <div className="flex h-dvh bg-stone-50 text-stone-900 dark:bg-stone-950 dark:text-stone-100">
            <aside className="hidden h-full w-56 shrink-0 flex-col border-r border-stone-200 bg-white md:flex dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                <Link href="/dashboard" className="px-5 pt-6 pb-2 font-serif text-xl tracking-tight">
                    {name}
                </Link>
                <Navigation user={user} team={team} teams={teams} url={url} onNavigate={closeMenu} />
            </aside>
            <div className="flex min-h-0 min-w-0 flex-1 flex-col">
                <header className="z-50 flex items-center justify-between border-b border-stone-200 bg-white px-4 py-3 md:hidden dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                    <Link href="/dashboard" onClick={closeMenu} className="font-serif text-xl tracking-tight">
                        {name}
                    </Link>
                    <div className="flex items-center gap-1">
                        <ThemeToggle compact />
                        <button
                            type="button"
                            className="rounded-md px-3 py-1.5 text-sm hover:bg-stone-100 dark:hover:bg-stone-800"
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
                            <div className="relative flex h-full w-56 flex-col border-r border-stone-200 bg-white dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                                <Navigation user={user} team={team} teams={teams} url={url} onNavigate={closeMenu} />
                            </div>
                        </div>
                    )}
                    <div className="flex-1 overflow-y-auto">
                        <div className="flex min-h-full flex-col">
                            <main className="mx-auto w-full max-w-5xl flex-1 px-6 py-10">
                                {typeof flash?.toast === 'string' && (
                                    <p className="mb-6 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 dark:border-emerald-900 dark:bg-emerald-950 dark:text-emerald-200">
                                        {flash.toast}
                                    </p>
                                )}
                                {children}
                            </main>
                            <Footer />
                        </div>
                    </div>
                </div>
            </div>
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
                        className="rounded-md px-3 py-1.5 text-sm hover:bg-stone-100 dark:hover:bg-stone-800"
                    >
                        Dashboard
                    </Link>
                ) : (
                    <>
                        <Link
                            href="/login"
                            className="rounded-md px-3 py-1.5 text-sm text-stone-600 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800"
                        >
                            Log in
                        </Link>
                        <Link
                            href="/register"
                            className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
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
        <footer className="border-t border-stone-200 dark:border-stone-800">
            <p className="mx-auto max-w-5xl px-6 py-6 text-xs text-stone-500 dark:text-stone-400">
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
                <div className="ml-4 flex flex-col gap-1 border-l border-stone-200 pl-2 dark:border-stone-800">
                    {children}
                </div>
            )}
        </div>
    );
}

function Chevron({ open }: { open: boolean }) {
    return (
        <svg
            viewBox="0 0 16 16"
            aria-hidden="true"
            className={`h-3 w-3 shrink-0 text-stone-400 dark:text-stone-500 ${open ? 'rotate-90' : ''}`}
        >
            <path
                d="M6 3.5 11 8 6 12.5"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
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
                    className="absolute right-0 bottom-full left-0 z-50 mb-2 flex flex-col gap-1 rounded-lg bg-white p-1 shadow-lg ring-1 ring-stone-950/10 dark:bg-stone-900 dark:shadow-none dark:ring-white/10"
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
                    <div className="border-t border-stone-200 pt-1 dark:border-stone-800">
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
            <Sun />
            <Moon />
            <span className={compact ? 'sr-only' : undefined}>
                <span className="dark:hidden">Dark mode</span>
                <span className="hidden dark:inline">Light mode</span>
            </span>
        </button>
    );
}

function Sun() {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            aria-hidden="true"
            className="hidden size-4 dark:inline"
        >
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M12 3v2.25m6.364.386-1.591 1.591M21 12h-2.25m-.386 6.364-1.591-1.591M12 18.75V21m-4.773-4.227-1.591 1.591M5.25 12H3m4.227-4.773L5.636 5.636M15.75 12a3.75 3.75 0 1 1-7.5 0 3.75 3.75 0 0 1 7.5 0Z"
            />
        </svg>
    );
}

function Moon() {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            aria-hidden="true"
            className="inline size-4 dark:hidden"
        >
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M21.752 15.002A9.72 9.72 0 0 1 18 15.75c-5.385 0-9.75-4.365-9.75-9.75 0-1.33.266-2.597.748-3.752A9.753 9.753 0 0 0 3 11.25C3 16.635 7.365 21 12.75 21a9.753 9.753 0 0 0 9.002-5.998Z"
            />
        </svg>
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
