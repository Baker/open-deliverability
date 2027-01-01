import { Link } from '@inertiajs/react';

export default function UserNav({ current }: { current: 'settings' | 'security' }) {
    return (
        <nav className="flex shrink-0 flex-col gap-1 text-base sm:text-sm md:w-40">
            <Tab href="/user/settings" active={current === 'settings'}>
                Settings
            </Tab>
            <Tab href="/user/security" active={current === 'security'}>
                Security
            </Tab>
        </nav>
    );
}

function Tab({ href, active, children }: { href: string; active: boolean; children: string }) {
    return (
        <Link
            href={href}
            aria-current={active ? 'page' : undefined}
            className={`rounded-md px-3 py-2 ${
                active
                    ? 'bg-stone-100 font-medium dark:bg-stone-800'
                    : 'text-stone-600 hover:bg-stone-100 dark:text-stone-300 dark:hover:bg-stone-800'
            }`}
        >
            {children}
        </Link>
    );
}
