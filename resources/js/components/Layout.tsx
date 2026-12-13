import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';

type User = {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
};

type Shared = {
    name: string;
    auth: { user: User | null };
};

export default function Layout({ children }: { children: ReactNode }) {
    const page = usePage<Shared>();
    const { name, auth } = page.props;
    const flash = page.flash as { toast?: string } | undefined;
    const url = page.url;
    const user = auth.user;
    const [menuOpen, setMenuOpen] = useState(false);
    const closeMenu = () => setMenuOpen(false);
    useEffect(() => {
        const id = (url.split('#')[1] || window.location.hash.slice(1)).split('?')[0];
        if (!id) return;
        document.getElementById(id)?.scrollIntoView();
    }, [url]);

    return (
        <div className="flex h-dvh bg-stone-50 text-stone-900">
            <aside className="hidden h-full w-56 shrink-0 flex-col border-r border-stone-200 bg-white md:flex">
                <Link href="/" className="px-5 pt-6 pb-2 font-serif text-xl tracking-tight">
                    {name}
                </Link>
                <Navigation user={user} url={url} onNavigate={closeMenu} />
            </aside>
            <div className="flex min-h-0 min-w-0 flex-1 flex-col">
                <header className="z-50 flex items-center justify-between border-b border-stone-200 bg-white px-4 py-3 md:hidden">
                    <Link href="/" onClick={closeMenu} className="font-serif text-xl tracking-tight">
                        {name}
                    </Link>
                    <button
                        type="button"
                        className="rounded-md px-3 py-1.5 text-sm hover:bg-stone-100"
                        aria-expanded={menuOpen}
                        onClick={() => setMenuOpen((open) => !open)}
                    >
                        Menu
                    </button>
                </header>
                <div className="relative flex min-h-0 flex-1 flex-col">
                    {menuOpen && (
                        <div className="absolute inset-0 z-40 md:hidden">
                            <button
                                type="button"
                                aria-label="Close menu"
                                className="absolute inset-0 bg-stone-900/30"
                                onClick={closeMenu}
                            />
                            <div className="relative flex h-full w-56 flex-col border-r border-stone-200 bg-white">
                                <Navigation user={user} url={url} onNavigate={closeMenu} />
                            </div>
                        </div>
                    )}
                    <div className="flex-1 overflow-y-auto">
                        <div className="flex min-h-full flex-col">
                            <main className="mx-auto w-full max-w-5xl flex-1 px-6 py-10">
                                {typeof flash?.toast === 'string' && (
                                    <p className="mb-6 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
                                        {flash.toast}
                                    </p>
                                )}
                                {children}
                            </main>
                            <footer className="border-t border-stone-200">
                                <p className="mx-auto max-w-5xl px-6 py-6 text-xs text-stone-500">
                                    © 2026{' '}
                                    <a href="https://baker-assets.com/" className="hover:text-stone-800">
                                        Baker Assets LLC
                                    </a>
                                </p>
                            </footer>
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

function Navigation({ user, url, onNavigate }: { user: User | null; url: string; onNavigate: () => void }) {
    if (!user) {
        return (
            <nav className="flex flex-1 flex-col gap-1 px-3 pb-4 text-sm">
                <NavLink href="/login" url={url} onNavigate={onNavigate}>
                    Log in
                </NavLink>
                <Link
                    href="/register"
                    onClick={onNavigate}
                    className="mt-2 rounded-md bg-stone-900 px-3 py-2 text-center text-white hover:bg-stone-700"
                >
                    Create account
                </Link>
            </nav>
        );
    }

    return (
        <nav className="flex flex-1 flex-col gap-1 px-3 pb-4 text-sm">
            <NavLink href="/dashboard" url={url} onNavigate={onNavigate}>
                Dashboard
            </NavLink>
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
            </Folder>
            <NavLink href="/seed-tests" url={url} onNavigate={onNavigate}>
                Seed tests
            </NavLink>
            {user.is_admin && (
                <>
                    <p className="px-3 pt-4 pb-1 text-xs text-stone-500">Admin</p>
                    <NavLink href="/admin/blocklists" url={url} onNavigate={onNavigate}>
                        Blocklists
                    </NavLink>
                    <NavLink href="/admin/seed-inboxes" url={url} onNavigate={onNavigate}>
                        Inboxes
                    </NavLink>
                </>
            )}
            <Form action="/logout" method="post" className="mt-auto pt-4">
                <button
                    type="submit"
                    onClick={onNavigate}
                    className="w-full rounded-md px-3 py-2 text-left text-stone-500 hover:bg-stone-100 hover:text-stone-800"
                >
                    Log out
                </button>
            </Form>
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
                className="flex w-full items-center gap-2 rounded-md px-3 py-2 text-left hover:bg-stone-100"
            >
                <Chevron open={open} />
                {label}
            </button>
            {open && <div className="ml-4 flex flex-col gap-1 border-l border-stone-200 pl-2">{children}</div>}
        </div>
    );
}

function Chevron({ open }: { open: boolean }) {
    return (
        <svg
            viewBox="0 0 16 16"
            aria-hidden="true"
            className={`h-3 w-3 shrink-0 text-stone-400 ${open ? 'rotate-90' : ''}`}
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
            className={`rounded-md px-3 py-2 ${active ? 'bg-stone-100 font-medium' : 'hover:bg-stone-100'}`}
        >
            {children}
        </Link>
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
        path.startsWith('/groups/')
    );
}

function current(url: string, href: string) {
    const path = pathOf(url);
    if (href === '/dashboard') return path === '/dashboard';
    return path === href || path.startsWith(`${href}/`);
}

function pathOf(url: string) {
    return url.split(/[?#]/)[0] || '/';
}
