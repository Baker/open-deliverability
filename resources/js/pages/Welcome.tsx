import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../components/Layout';
import { primaryButtonClass, secondaryButtonClass } from '../ui';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    return (
        <div className="mx-auto flex max-w-2xl flex-col gap-6 py-6">
            <p className="text-base font-medium text-stone-500 sm:text-sm dark:text-stone-400">Deliverability</p>
            <h1 className="font-serif text-5xl tracking-tight text-balance">
                See where mail lands, and what is blocking it.
            </h1>
            <p className="text-lg leading-relaxed text-pretty text-stone-600 dark:text-stone-400">
                Watch sending IPs and domains against public blocklists, and run seed tests that record inbox,
                promotions, and spam placement along with the headers each mailbox received.
            </p>
            <div className="flex gap-3">
                <Link href="/register" className={primaryButtonClass}>
                    Create account
                </Link>
                <Link href="/login" className={secondaryButtonClass}>
                    Log in
                </Link>
            </div>
            <p className="pt-10 text-xs text-stone-400 dark:text-stone-500">Built with Laravel Go {laravelVersion}.</p>
        </div>
    );
}

Welcome.layout = (page: ReactNode) => pageLayout(page);
