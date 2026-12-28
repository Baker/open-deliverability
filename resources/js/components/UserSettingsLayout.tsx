import type { ReactNode } from 'react';

import UserNav from './UserNav';

const descriptions = {
    settings:
        'Update your name, or change the email address on this account. A new address has to be confirmed before it counts as verified.',
    security: 'Update the password for this account, and turn two-factor authentication on or off.',
};

export default function UserSettingsLayout({
    current,
    title,
    children,
}: {
    current: 'settings' | 'security';
    title: string;
    children: ReactNode;
}) {
    const other = current === 'settings' ? 'security' : 'settings';

    return (
        <div className="mx-auto max-w-3xl">
            <h1 className="font-serif text-3xl">{title}</h1>
            <div className="mt-2 grid text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                <p className="col-start-1 row-start-1">{descriptions[current]}</p>
                <p className="invisible col-start-1 row-start-1" aria-hidden="true">
                    {descriptions[other]}
                </p>
            </div>
            <div className="mt-8 flex flex-col gap-8 md:flex-row md:items-start">
                <UserNav current={current} />
                <div className="min-w-0 flex-1">{children}</div>
            </div>
        </div>
    );
}

export function UserSettingsSection({
    title,
    spaced = false,
    children,
}: {
    title: string;
    spaced?: boolean;
    children: ReactNode;
}) {
    return (
        <section className={spaced ? 'mt-12' : undefined}>
            <h2 className="font-serif text-2xl">{title}</h2>
            {children}
        </section>
    );
}
