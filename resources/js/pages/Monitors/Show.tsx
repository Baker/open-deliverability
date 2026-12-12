import { Form, Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import TimeCell, { Time } from '../../components/TimeCell';
import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';

type Monitor = {
    id: number;
    label: string;
    address?: string;
    domain?: string;
    last_status: string;
};

type Check = {
    id: number;
    status: string;
    return_code: string | null;
    note?: string;
    checked_at: string;
    blocklist?: { name: string; zone: string; delist_url?: string | null } | null;
};

type Listing = {
    name: string;
    zone: string;
    return_code?: string;
    note?: string;
    delist_url?: string;
    started_at: string;
    ended_at?: string;
};

type Props = {
    kind: 'ip' | 'domain';
    monitor: Monitor;
    checks: Check[];
    listings?: Listing[];
};

const headClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm';
const cellClass = 'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm';
const linkClass =
    'text-stone-500 hover:text-stone-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500';

export default function Show({ kind, monitor, checks, listings = [] }: Props) {
    const target = kind === 'ip' ? monitor.address : monitor.domain;
    const checkURL = kind === 'ip' ? `/monitored-ips/${monitor.id}/checks` : `/monitored-domains/${monitor.id}/checks`;
    const watched = kind === 'ip' ? 'IP' : 'domain';
    const latest = new Map<string, Check>();
    for (const check of checks) {
        const name = check.blocklist?.name ?? 'List';
        if (!latest.has(name)) latest.set(name, check);
    }
    const results = [...latest.values()].sort(byAttention);
    const listedCount = results.filter((check) => check.status === 'listed').length;
    const errorCount = results.filter((check) => check.status === 'error').length;
    const lastCheckedAt = checks.reduce<string | null>((latestAt, check) => {
        if (!latestAt || check.checked_at > latestAt) return check.checked_at;
        return latestAt;
    }, null);
    const lastChecked = lastCheckedAt ? formatWhen(lastCheckedAt) : null;
    const [checkedOpen, setCheckedOpen] = useState(false);

    return (
        <div className="flex flex-col gap-10">
            <header className="flex flex-col gap-3">
                <p className="text-base sm:text-sm">
                    <Link href="/monitors" className={linkClass}>
                        Monitors
                    </Link>
                </p>
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex min-w-0 flex-col gap-2">
                        <div className="flex min-w-0 flex-wrap items-center gap-3">
                            <h1 className="font-serif text-3xl tracking-tight text-balance">{target}</h1>
                            {monitor.label && (
                                <p className="rounded-full bg-stone-100 px-2.5 py-0.5 text-base font-medium text-stone-700 sm:text-sm">
                                    {monitor.label}
                                </p>
                            )}
                        </div>
                        <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6">
                            {kind === 'ip'
                                ? 'Blocklist results for this sending IP.'
                                : 'Blocklist results for this sending domain.'}
                        </p>
                    </div>
                    <div className="flex items-center gap-3">
                        <span
                            className="relative"
                            onMouseEnter={() => setCheckedOpen(true)}
                            onMouseLeave={() => setCheckedOpen(false)}
                        >
                            <Status value={monitor.last_status} />
                            {lastChecked && (
                                <div
                                    role="tooltip"
                                    className={`pointer-events-none absolute top-[calc(100%+--spacing(2))] right-0 z-10 rounded-md bg-stone-900 px-2.5 py-1.5 text-white shadow-lg ${checkedOpen ? 'opacity-100' : 'opacity-0'}`}
                                >
                                    <p className="text-base whitespace-nowrap sm:text-sm">Last checked {lastChecked}</p>
                                </div>
                            )}
                        </span>
                        <Form action={checkURL} method="post">
                            <button
                                type="submit"
                                className="rounded-md bg-stone-900 px-3 py-2 text-sm text-white hover:bg-stone-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500"
                            >
                                Check now
                            </button>
                        </Form>
                    </div>
                </div>
            </header>

            {checks.length > 0 && (
                <div className="@container">
                    <div className="grid grid-cols-2 gap-x-6 gap-y-6 @min-[40rem]:grid-cols-3">
                        <Stat
                            label="Listed"
                            value={listedCount}
                            detail={listedCount === 0 ? 'None listed.' : 'On a blocklist now.'}
                            alertValue={listedCount > 0}
                        />
                        <Stat
                            label="Errors"
                            value={errorCount}
                            detail={errorCount === 0 ? 'None failed.' : 'Lookups that failed.'}
                        />
                        <Stat label="Blocklists" value={results.length} detail="In this check." />
                    </div>
                </div>
            )}

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl tracking-tight text-balance">Latest lookups</h2>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6">
                        The newest lookup on each list. Hits and failures come first.
                    </p>
                </div>
                {results.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6">No checks yet.</p>
                ) : (
                    <DataTable>
                        <thead>
                            <tr>
                                <th className={headClass}>List</th>
                                <th className={headClass}>Zone</th>
                                <th className={headClass}>Code</th>
                                <th className={headClass}>Note</th>
                                <th className={headClass}>Result</th>
                                <th className={`${headClass} text-right`}>Delist</th>
                            </tr>
                        </thead>
                        <tbody>
                            {results.map((check) => (
                                <tr key={check.id}>
                                    <td className={`${cellClass} font-medium text-stone-900`}>
                                        {check.blocklist?.name ?? 'List'}
                                    </td>
                                    <td className={`${cellClass} text-stone-600`}>{check.blocklist?.zone}</td>
                                    <td className={`${cellClass} text-stone-600 tabular-nums`}>
                                        {check.return_code ?? ''}
                                    </td>
                                    <td className={`${cellClass} text-stone-600`}>{check.note ?? ''}</td>
                                    <td className={cellClass}>
                                        <Status value={check.status} />
                                    </td>
                                    <td className={`${cellClass} text-right`}>
                                        {check.status === 'listed' && (
                                            <Delist url={check.blocklist?.delist_url} target={target} />
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </DataTable>
                )}
            </section>

            {checks.length > 0 && (
                <section className="flex flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <h2 className="font-serif text-2xl tracking-tight text-balance">History</h2>
                        <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6">
                            One row for each stretch on a blocklist.
                        </p>
                    </div>
                    {listings.length === 0 ? (
                        <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6">
                            This {watched} has not been listed.
                        </p>
                    ) : (
                        <DataTable>
                            <thead>
                                <tr>
                                    <th className={headClass}>List</th>
                                    <th className={headClass}>Zone</th>
                                    <th className={headClass}>Code</th>
                                    <th className={headClass}>Note</th>
                                    <th className={headClass}>From</th>
                                    <th className={headClass}>Until</th>
                                    <th className={`${headClass} text-right`}>Delist</th>
                                </tr>
                            </thead>
                            <tbody>
                                {listings.map((listing) => (
                                    <tr key={`${listing.name}-${listing.started_at}`}>
                                        <td className={`${cellClass} font-medium text-stone-900`}>{listing.name}</td>
                                        <td className={`${cellClass} text-stone-600`}>{listing.zone}</td>
                                        <td className={`${cellClass} text-stone-600 tabular-nums`}>
                                            {listing.return_code ?? ''}
                                        </td>
                                        <td className={`${cellClass} text-stone-600`}>{listing.note ?? ''}</td>
                                        <TimeCell
                                            value={listing.started_at}
                                            className={`${cellClass} text-stone-600 tabular-nums`}
                                        />
                                        {listing.ended_at ? (
                                            <TimeCell
                                                value={listing.ended_at}
                                                prefix="until"
                                                className={`${cellClass} text-stone-600 tabular-nums`}
                                            />
                                        ) : (
                                            <td className={`${cellClass} text-red-700 tabular-nums`}>still listed</td>
                                        )}
                                        <td className={`${cellClass} text-right`}>
                                            {!listing.ended_at && <Delist url={listing.delist_url} target={target} />}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </DataTable>
                    )}
                    {lastCheckedAt && (
                        <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6">
                            Last checked <Time value={lastCheckedAt} />
                        </p>
                    )}
                </section>
            )}
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);

function Stat({
    label,
    value,
    detail,
    alertValue,
}: {
    label: string;
    value: number;
    detail: string;
    alertValue?: boolean;
}) {
    return (
        <div className="grid min-w-0 gap-1">
            <p className="truncate text-base text-stone-500 sm:text-sm">{label}</p>
            <p
                className={`truncate font-serif text-3xl tabular-nums tracking-tight sm:text-2xl ${alertValue ? 'text-red-700' : ''}`}
            >
                {value.toLocaleString('en-US')}
            </p>
            <p className="truncate text-base text-stone-500 sm:text-sm">{detail}</p>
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

function byAttention(a: Check, b: Check) {
    const rank = (status: string) => (status === 'listed' ? 0 : status === 'error' ? 1 : 2);
    const byStatus = rank(a.status) - rank(b.status);
    if (byStatus !== 0) return byStatus;
    return (a.blocklist?.name ?? '').localeCompare(b.blocklist?.name ?? '');
}

function formatWhen(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '';
    return date.toLocaleString();
}

function Delist({ url, target }: { url?: string | null; target?: string }) {
    const href = delistHref(url, target);
    if (!href) return null;

    return (
        <a
            href={href}
            target="_blank"
            rel="noreferrer"
            className="relative inline-flex rounded-md border border-stone-950/10 px-2.5 py-1 text-stone-800 hover:bg-stone-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500"
        >
            <span
                className="pointer-fine:hidden absolute top-1/2 left-1/2 size-[max(100%,3rem)] -translate-1/2"
                aria-hidden="true"
            />
            Delist
        </a>
    );
}

function delistHref(url?: string | null, target?: string) {
    if (!url || !target) return null;
    return url.replaceAll('{target}', encodeURIComponent(target));
}
