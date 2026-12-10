import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../components/Layout';

interface Props {
    laravelVersion: string;
}

export default function Welcome({ laravelVersion }: Props) {
    return (
        <div className="mx-auto max-w-2xl py-16">
            <p className="text-sm font-medium tracking-wide text-stone-500 uppercase">Deliverability</p>
            <h1 className="mt-3 font-serif text-5xl tracking-tight">See where mail lands, and what is blocking it.</h1>
            <p className="mt-6 text-lg leading-relaxed text-stone-600">
                Watch sending IPs and domains against public blocklists, and run seed tests that record inbox,
                promotions, and spam placement along with the headers each mailbox received.
            </p>
            <div className="mt-8 flex gap-3">
                <Link
                    href="/register"
                    className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
                >
                    Create account
                </Link>
                <Link href="/login" className="rounded-md border border-stone-300 px-4 py-2 text-sm hover:bg-white">
                    Log in
                </Link>
            </div>
            <p className="mt-16 text-xs text-stone-400">Built with Laravel Go {laravelVersion}.</p>
        </div>
    );
}

Welcome.layout = (page: ReactNode) => pageLayout(page);
