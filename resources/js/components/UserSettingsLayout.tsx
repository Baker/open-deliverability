import type { ReactNode } from 'react';

import { leadClass, pageTitleClass, sectionTitleClass } from '../ui';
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
        <div className="flex flex-col gap-10">
            <div className="flex flex-col gap-2">
                <h1 className={pageTitleClass}>{title}</h1>
                <div className={`grid leading-relaxed ${leadClass}`}>
                    <p className="col-start-1 row-start-1">{descriptions[current]}</p>
                    <p className="invisible col-start-1 row-start-1" aria-hidden="true">
                        {descriptions[other]}
                    </p>
                </div>
            </div>
            <div className="flex flex-col gap-8 md:flex-row md:items-start">
                <UserNav current={current} />
                <div className="flex min-w-0 flex-1 flex-col gap-10">{children}</div>
            </div>
        </div>
    );
}

export function UserSettingsSection({
    title,
    children,
}: {
    title: string;
    spaced?: boolean;
    children: ReactNode;
}) {
    return (
        <section className="flex flex-col gap-4">
            <h2 className={sectionTitleClass}>{title}</h2>
            {children}
        </section>
    );
}
