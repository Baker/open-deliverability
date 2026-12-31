import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../components/Layout';
import Status from '../components/Status';
import TimeCell, { Time } from '../components/TimeCell';
import { displayName } from '../displayName';
import { ProvisionalBadge } from '../components/ProvisionalBadge';
import { placementEmptyMessage, placementSummaryText, type PlacementSummaryData } from '../components/PlacementSummary';

type SeedTest = {
    id: number;
    subject: string;
    from_address: string;
    status: string;
    received_at: string;
    placements_count?: number;
    placements?: Record<string, number>;
    placement_summary?: PlacementSummaryData;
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

const headClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
const cellClass =
    'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm dark:border-white/5';
const linkClass =
    'hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500';
const sectionLinkClass =
    'shrink-0 text-stone-500 hover:text-stone-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-400 dark:hover:text-stone-200';

export default function Dashboard({ counts, listed, checks, tests }: Props) {
    const listedCount = counts.listed_ips + counts.listed_domains;

    return (
        <div className="flex flex-col gap-10">
            <div className="flex flex-col gap-2">
                <h1 className="font-serif text-3xl tracking-tight text-balance">Dashboard</h1>
                <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                    Blocklist hits on the IPs and domains you send from, and where the latest seed mail landed.
                </p>
            </div>

            <div className="@container">
                <div className="grid grid-cols-2 gap-x-6 gap-y-6 @min-[40rem]:grid-cols-3">
                    <Stat label="Listed" value={listedCount} detail="IPs and domains." alertValue={listedCount > 0} />
                    <Stat
                        label="IPs"
                        value={counts.ips}
                        detail={listedDetail(counts.listed_ips)}
                        alertDetail={counts.listed_ips > 0}
                    />
                    <Stat
                        label="Domains"
                        value={counts.domains}
                        detail={listedDetail(counts.listed_domains)}
                        alertDetail={counts.listed_domains > 0}
                    />
                </div>
            </div>

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl tracking-tight text-balance">Listed now</h2>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        On a blocklist right now. Mail from these often gets refused or filed as spam.
                    </p>
                </div>
                {listed.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        Nothing is listed.
                    </p>
                ) : (
                    <DataTable>
                        <thead>
                            <tr>
                                <th className={headClass}>Address</th>
                                <th className={headClass}>Kind</th>
                                <th className={headClass}>Label</th>
                            </tr>
                        </thead>
                        <tbody>
                            {listed.map((monitor) => (
                                <tr key={`${monitor.kind}-${monitor.id}`}>
                                    <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                        <Link href={monitorHref(monitor)} className={linkClass}>
                                            {monitor.target}
                                        </Link>
                                    </td>
                                    <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                        {kindLabel(monitor.kind)}
                                    </td>
                                    <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                        {displayName(monitor.label)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </DataTable>
                )}
            </section>

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <div className="flex items-baseline justify-between gap-4 text-base sm:text-sm">
                        <h2 className="min-w-0 font-serif text-2xl tracking-tight text-balance">Recent checks</h2>
                        <span className="flex shrink-0 items-center gap-4">
                            <Link href="/monitored-ips" className={sectionLinkClass}>
                                IP addresses
                            </Link>
                            <Link href="/monitored-domains" className={sectionLinkClass}>
                                Domains
                            </Link>
                        </span>
                    </div>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        The newest scan of each monitor. The fraction is lists that returned a hit. A lookup error is
                        not a hit.
                    </p>
                </div>
                {checks.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No blocklist checks yet.
                    </p>
                ) : (
                    <DataTable>
                        <thead>
                            <tr>
                                <th className={headClass}>Address</th>
                                <th className={headClass}>Checked</th>
                                <th className={headClass}>Hits</th>
                                <th className={headClass}>Result</th>
                            </tr>
                        </thead>
                        <tbody>
                            {checks.map((check) => (
                                <tr key={`${check.href}-${check.checked_at}`}>
                                    <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                        <Link href={check.href} className={linkClass}>
                                            {check.target || 'Monitor'}
                                        </Link>
                                    </td>
                                    <TimeCell
                                        value={check.checked_at}
                                        className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}
                                    />
                                    <td className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}>
                                        {check.listed}/{check.total}
                                    </td>
                                    <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                        <Status value={check.status} />
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </DataTable>
                )}
            </section>

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <div className="flex items-baseline justify-between gap-4 text-base sm:text-sm">
                        <h2 className="min-w-0 font-serif text-2xl tracking-tight text-balance">Recent seed tests</h2>
                        <Link href="/seed-tests" className={sectionLinkClass}>
                            All tests
                        </Link>
                    </div>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        Mail that reached a trigger address. Each row shows inbox, spam, missing, and the other folders
                        as counts and shares of every seed inbox on that test.
                    </p>
                </div>
                {tests.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No seed tests yet.
                    </p>
                ) : (
                    <ul role="list" className="divide-y divide-stone-950/10 dark:divide-white/10">
                        {tests.map((test) => {
                            const meta = seedMeta(test);
                            const emptyPlacement = placementEmptyMessage(test.placement_summary);
                            const showStatus = !(test.placement_summary?.provisional && test.status === 'complete');
                            return (
                                <li
                                    key={test.id}
                                    className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between sm:gap-4 sm:py-2.5"
                                >
                                    <div className="min-w-0 flex-1">
                                        <p className="text-base font-medium sm:text-sm">
                                            <Link href={`/seed-tests/${test.id}`} className={linkClass}>
                                                {test.subject || '(no subject)'}
                                            </Link>
                                        </p>
                                        <div className="mt-1 flex flex-col gap-1 text-base sm:flex-row sm:flex-wrap sm:items-baseline sm:gap-x-2 sm:text-sm">
                                            <span className="text-pretty text-stone-500 dark:text-stone-400">
                                                {test.from_address}
                                            </span>
                                            {test.received_at && (
                                                <>
                                                    <span
                                                        aria-hidden
                                                        className="hidden text-stone-400 sm:inline dark:text-stone-500"
                                                    >
                                                        ·
                                                    </span>
                                                    <span className="text-stone-500 dark:text-stone-400">
                                                        <Time value={test.received_at} />
                                                    </span>
                                                </>
                                            )}
                                        </div>
                                        {(meta || emptyPlacement) && (
                                            <p className="mt-1 text-base text-pretty text-stone-600 sm:text-sm dark:text-stone-300">
                                                {emptyPlacement || meta}
                                            </p>
                                        )}
                                    </div>
                                    <span className="flex shrink-0 flex-wrap items-center gap-2 sm:justify-end">
                                        {test.placement_summary?.provisional && (
                                            <ProvisionalBadge
                                                compact
                                                pending={test.placement_summary.counts.pending ?? 0}
                                                total={test.placement_summary.total}
                                            />
                                        )}
                                        {showStatus && <Status value={test.status} />}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                )}
            </section>
        </div>
    );
}

Dashboard.layout = (page: ReactNode) => pageLayout(page);

function Stat({
    label,
    value,
    detail,
    alertValue,
    alertDetail,
}: {
    label: string;
    value: number;
    detail: string;
    alertValue?: boolean;
    alertDetail?: boolean;
}) {
    return (
        <div className="grid min-w-0 gap-1">
            <p className="truncate text-base text-stone-500 sm:text-sm dark:text-stone-400">{label}</p>
            <p
                className={`truncate font-serif text-3xl tabular-nums tracking-tight sm:text-2xl ${alertValue ? 'text-red-700 dark:text-red-300' : ''}`}
            >
                {value.toLocaleString('en-US')}
            </p>
            <p
                className={`truncate text-base sm:text-sm ${alertDetail ? 'text-red-700 dark:text-red-300' : 'text-stone-500 dark:text-stone-400'}`}
            >
                {detail}
            </p>
        </div>
    );
}

function DataTable({ children }: { children: ReactNode }) {
    return (
        <div className="-mx-6 -my-2 overflow-x-auto whitespace-nowrap">
            <div className="inline-block min-w-full px-6 py-2 align-middle">
                <table className="w-full text-left">{children}</table>
            </div>
        </div>
    );
}

function monitorHref(monitor: Listed): string {
    return monitor.kind === 'domain' ? `/monitored-domains/${monitor.id}` : `/monitored-ips/${monitor.id}`;
}

function kindLabel(kind: string): string {
    if (kind === 'domain') return 'Domain';
    if (kind === 'ip') return 'IP';
    return kind;
}

function listedDetail(count: number): string {
    if (count === 0) return 'None listed.';
    if (count === 1) return '1 listed.';
    return `${count.toLocaleString('en-US')} listed.`;
}

function seedMeta(test: SeedTest): string {
    if (placementEmptyMessage(test.placement_summary)) {
        return '';
    }
    const summary = placementSummaryText(test.placement_summary);
    if (summary) {
        return summary;
    }
    if (typeof test.placements_count === 'number' && test.placements_count > 0) {
        return test.placements_count === 1 ? '1 seed inbox' : `${test.placements_count} seed inboxes`;
    }
    return '';
}
