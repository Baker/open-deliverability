import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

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
    const { name, auth } = usePage<Shared>().props;
    const flash = usePage().flash as { toast?: string } | undefined;
    const user = auth.user;

    return (
        <div className="flex min-h-screen flex-col bg-stone-50 text-stone-900">
            <header className="border-b border-stone-200 bg-white">
                <div className="mx-auto flex max-w-5xl items-center justify-between gap-6 px-6 py-4">
                    <Link href="/" className="font-serif text-xl tracking-tight">
                        {name}
                    </Link>
                    <nav className="flex items-center gap-4 text-sm">
                        {user ? (
                            <>
                                <Link href="/dashboard" className="hover:text-stone-600">
                                    Dashboard
                                </Link>
                                <Link href="/monitors" className="hover:text-stone-600">
                                    Monitors
                                </Link>
                                <Link href="/seed-tests" className="hover:text-stone-600">
                                    Seed tests
                                </Link>
                                {user.is_admin && (
                                    <>
                                        <Link href="/admin/blocklists" className="hover:text-stone-600">
                                            Block lists
                                        </Link>
                                        <Link href="/admin/seed-inboxes" className="hover:text-stone-600">
                                            Inboxes
                                        </Link>
                                    </>
                                )}
                                <Form action="/logout" method="post">
                                    <button type="submit" className="text-stone-500 hover:text-stone-800">
                                        Log out
                                    </button>
                                </Form>
                            </>
                        ) : (
                            <>
                                <Link href="/login" className="hover:text-stone-600">
                                    Log in
                                </Link>
                                <Link
                                    href="/register"
                                    className="rounded-md bg-stone-900 px-3 py-1.5 text-white hover:bg-stone-700"
                                >
                                    Create account
                                </Link>
                            </>
                        )}
                    </nav>
                </div>
            </header>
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
    );
}

export function pageLayout(page: ReactNode) {
    return <Layout>{page}</Layout>;
}
