import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';

type SeedTest = {
    id: number;
    subject: string;
    from_address: string;
    status: string;
    received_at: string;
    placements_count: number;
};

export default function Index({ tests }: { tests: SeedTest[] }) {
    return (
        <div>
            <div className="flex items-center justify-between gap-4">
                <h1 className="font-serif text-3xl">Seed tests</h1>
                <Link
                    href="/seed-list"
                    className="shrink-0 rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50"
                >
                    View seed list
                </Link>
            </div>
            <ul className="mt-8 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                {tests.length === 0 && (
                    <li className="px-4 py-6 text-sm text-stone-500">
                        Tests appear here after Inbound Parse receives mail at one of your trigger addresses.
                    </li>
                )}
                {tests.map((test) => (
                    <li key={test.id} className="flex items-center justify-between gap-4 px-4 py-3">
                        <div>
                            <Link href={`/seed-tests/${test.id}`} className="font-medium hover:underline">
                                {test.subject || '(no subject)'}
                            </Link>
                            <p className="text-sm text-stone-500">
                                {test.from_address} · {test.placements_count} inboxes
                            </p>
                        </div>
                        <Status value={test.status} />
                    </li>
                ))}
            </ul>
        </div>
    );
}

Index.layout = (page: ReactNode) => pageLayout(page);
