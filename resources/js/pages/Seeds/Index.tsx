import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';
import { Pager, type Paginator } from '../Monitors/list';
import {
    emptyClass,
    listClass,
    listRowClass,
    mutedClass,
    pageClass,
    pageTitleClass,
    secondaryButtonClass,
} from '../../ui';

type SeedTest = {
    id: number;
    subject: string;
    from_address: string;
    status: string;
    received_at: string;
    placements_count: number;
};

export default function Index({ tests }: { tests: Paginator<SeedTest> }) {
    const rows = tests.data;
    return (
        <div className={pageClass}>
            <div className="flex items-center justify-between gap-4">
                <h1 className={pageTitleClass}>Seed tests</h1>
                <Link href="/seed-list" className={`shrink-0 ${secondaryButtonClass}`}>
                    View seed list
                </Link>
            </div>
            <ul className={listClass}>
                {rows.length === 0 && (
                    <li className={emptyClass}>
                        Tests appear here after Inbound Parse receives mail at one of your trigger addresses.
                    </li>
                )}
                {rows.map((test) => (
                    <li key={test.id} className={listRowClass}>
                        <div className="flex flex-col gap-1">
                            <Link href={`/seed-tests/${test.id}`} className="font-medium hover:underline">
                                {test.subject || '(no subject)'}
                            </Link>
                            <p className={mutedClass}>
                                {test.from_address} · {test.placements_count} inboxes
                            </p>
                        </div>
                        <Status value={test.status} />
                    </li>
                ))}
            </ul>
            <Pager page={tests} />
        </div>
    );
}

Index.layout = (page: ReactNode) => pageLayout(page);
