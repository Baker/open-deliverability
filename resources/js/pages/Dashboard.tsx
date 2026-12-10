import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../components/Layout';
import Status from '../components/Status';

type SeedTest = {
    id: number;
    subject: string;
    from_address: string;
    status: string;
    received_at: string;
};

type Listed = { kind: string; id: number; label: string; target: string };

type Check = {
    target: string;
    href: string;
    listed: number;
    total: number;
    status: string;
    checked_at: string;
};

type Props = {
    counts: {
        ips: number;
        domains: number;
        listed_ips: number;
        listed_domains: number;
    };
    listed: Listed[];
    checks: Check[];
    tests: SeedTest[];
};

export default function Dashboard({ counts, listed, checks, tests }: Props) {
    const listedCount = counts.listed_ips + counts.listed_domains;

    return (
        <div>
            <h1 className="font-serif text-3xl">Dashboard</h1>
            <div className="mt-8 grid gap-4 sm:grid-cols-3">
                <Stat label="Listed" value={listedCount} />
                <Stat label="IPs" value={counts.ips} />
                <Stat label="Domains" value={counts.domains} />
            </div>
            <section className="mt-10">
                <h2 className="font-serif text-2xl">Listed now</h2>
                <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {listed.length === 0 && <li className="px-4 py-6 text-sm text-stone-500">Nothing is listed.</li>}
                    {listed.map((monitor) => (
                        <li
                            key={`${monitor.kind}-${monitor.id}`}
                            className="flex items-center justify-between gap-4 px-4 py-3"
                        >
                            <div>
                                <Link
                                    href={
                                        monitor.kind === 'domain'
                                            ? `/monitored-domains/${monitor.id}`
                                            : `/monitored-ips/${monitor.id}`
                                    }
                                    className="font-medium hover:underline"
                                >
                                    {monitor.target}
                                </Link>
                                {monitor.label && <p className="text-sm text-stone-500">{monitor.label}</p>}
                            </div>
                            <Status value="listed" />
                        </li>
                    ))}
                </ul>
            </section>
            <section className="mt-10">
                <h2 className="font-serif text-2xl">Recent checks</h2>
                <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {checks.length === 0 && (
                        <li className="px-4 py-6 text-sm text-stone-500">No blocklist checks yet.</li>
                    )}
                    {checks.map((check) => (
                        <li
                            key={`${check.href}-${check.checked_at}`}
                            className="flex items-center justify-between gap-4 px-4 py-3"
                        >
                            <div>
                                <Link href={check.href} className="font-medium hover:underline">
                                    {check.target || 'Monitor'}
                                </Link>
                                <p className="text-sm text-stone-500">{new Date(check.checked_at).toLocaleString()}</p>
                            </div>
                            <div className="flex items-center gap-3">
                                <span className="text-sm tabular-nums text-stone-500">
                                    {check.listed}/{check.total}
                                </span>
                                <Status value={check.status} />
                            </div>
                        </li>
                    ))}
                </ul>
            </section>
            <section className="mt-10">
                <div className="flex items-center justify-between">
                    <h2 className="font-serif text-2xl">Recent seed tests</h2>
                    <Link href="/seed-tests" className="text-sm text-stone-500 hover:text-stone-800">
                        All tests
                    </Link>
                </div>
                <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {tests.length === 0 && <li className="px-4 py-6 text-sm text-stone-500">No seed tests yet.</li>}
                    {tests.map((test) => (
                        <li key={test.id} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div>
                                <Link href={`/seed-tests/${test.id}`} className="font-medium hover:underline">
                                    {test.subject || '(no subject)'}
                                </Link>
                                <p className="text-sm text-stone-500">{test.from_address}</p>
                            </div>
                            <Status value={test.status} />
                        </li>
                    ))}
                </ul>
            </section>
        </div>
    );
}

Dashboard.layout = (page: ReactNode) => pageLayout(page);

function Stat({ label, value }: { label: string; value: number }) {
    return (
        <div className="rounded-lg border border-stone-200 bg-white px-4 py-5">
            <p className="text-sm text-stone-500">{label}</p>
            <p className="mt-1 font-serif text-3xl">{value}</p>
        </div>
    );
}
