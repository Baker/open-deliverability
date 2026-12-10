import { Form, Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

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
    blocklist?: { name: string; zone: string } | null;
};

type Listing = {
    name: string;
    zone: string;
    return_code?: string;
    note?: string;
    started_at: string;
    ended_at?: string;
};

type Props = {
    kind: 'ip' | 'domain';
    monitor: Monitor;
    checks: Check[];
    listings?: Listing[];
};

export default function Show({ kind, monitor, checks, listings = [] }: Props) {
    const target = kind === 'ip' ? monitor.address : monitor.domain;
    const checkURL = kind === 'ip' ? `/monitored-ips/${monitor.id}/checks` : `/monitored-domains/${monitor.id}/checks`;
    const watched = kind === 'ip' ? 'IP' : 'domain';
    const latest = new Map<string, Check>();
    for (const check of checks) {
        const name = check.blocklist?.name ?? 'List';
        if (!latest.has(name)) latest.set(name, check);
    }
    const lastCheckedAt = checks.reduce<string | null>((latestAt, check) => {
        if (!latestAt || check.checked_at > latestAt) return check.checked_at;
        return latestAt;
    }, null);
    const lastChecked = lastCheckedAt ? new Date(lastCheckedAt).toLocaleString() : null;
    const [checkedOpen, setCheckedOpen] = useState(false);

    return (
        <div>
            <Link href="/monitors" className="text-sm text-stone-500 hover:text-stone-800">
                Monitors
            </Link>
            <div className="mt-3 flex flex-wrap items-center justify-between gap-4">
                <div className="flex flex-wrap items-center gap-3">
                    <h1 className="font-serif text-3xl">{target}</h1>
                    {monitor.label && (
                        <span className="rounded-full bg-stone-100 px-2.5 py-0.5 text-sm font-medium text-stone-700">
                            {monitor.label}
                        </span>
                    )}
                </div>
                <div className="flex items-center gap-3">
                    <span
                        className="relative"
                        onMouseEnter={() => setCheckedOpen(true)}
                        onMouseLeave={() => setCheckedOpen(false)}
                    >
                        <Status value={monitor.last_status} />
                        {lastChecked && (
                            <span
                                role="tooltip"
                                className={`pointer-events-none absolute top-full right-0 z-10 mt-2 whitespace-nowrap rounded-md bg-stone-900 px-2.5 py-1.5 text-xs text-white shadow-lg ${checkedOpen ? 'opacity-100' : 'opacity-0'}`}
                            >
                                Last checked {lastChecked}
                            </span>
                        )}
                    </span>
                    <Form action={checkURL} method="post">
                        <button
                            type="submit"
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
                        >
                            Check now
                        </button>
                    </Form>
                </div>
            </div>
            <ul className="mt-8 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                {latest.size === 0 && <li className="px-4 py-6 text-sm text-stone-500">No checks yet.</li>}
                {[...latest.entries()].map(([name, check]) => (
                    <li key={check.id} className="flex items-center justify-between gap-4 px-4 py-3">
                        <div>
                            <p className="font-medium">{name}</p>
                            <p className="text-sm text-stone-500">
                                {check.blocklist?.zone}
                                {check.return_code ? ` · ${check.return_code}` : ''}
                                {check.note ? ` · ${check.note}` : ''}
                            </p>
                        </div>
                        <div className="flex items-center gap-3">
                            <Status value={check.status} />
                            {check.status === 'listed' && <Delist zone={check.blocklist?.zone} target={target} />}
                        </div>
                    </li>
                ))}
            </ul>
            {checks.length > 0 && (
                <section className="mt-10">
                    <h2 className="font-serif text-2xl">History</h2>
                    <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                        {listings.length === 0 && (
                            <li className="px-4 py-6 text-sm text-stone-500">This {watched} has not been listed.</li>
                        )}
                        {listings.map((listing) => (
                            <li
                                key={`${listing.name}-${listing.started_at}`}
                                className="flex items-center justify-between gap-4 px-4 py-3"
                            >
                                <div>
                                    <p className="font-medium">{listing.name}</p>
                                    <p className="text-sm text-stone-500">
                                        {listing.zone}
                                        {listing.return_code ? ` · ${listing.return_code}` : ''}
                                        {listing.note ? ` · ${listing.note}` : ''}
                                        {' · '}
                                        Listed from {new Date(listing.started_at).toLocaleString()}
                                        {listing.ended_at
                                            ? ` until ${new Date(listing.ended_at).toLocaleString()}`
                                            : ' · still listed'}
                                    </p>
                                </div>
                                {!listing.ended_at && <Delist zone={listing.zone} target={target} />}
                            </li>
                        ))}
                    </ul>
                    {lastChecked && <p className="mt-3 text-sm text-stone-400">Last checked {lastChecked}</p>}
                </section>
            )}
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);

function Delist({ zone, target }: { zone?: string; target?: string }) {
    const href = removalPage(zone, target);
    if (!href) return null;

    return (
        <a
            href={href}
            target="_blank"
            rel="noreferrer"
            className="shrink-0 rounded-md border border-stone-300 px-2.5 py-1 text-sm text-stone-800 hover:bg-stone-50"
        >
            Delist
        </a>
    );
}

function removalPage(zone?: string, target?: string) {
    if (!zone || !target) return null;
    const value = encodeURIComponent(target);
    switch (zone) {
        case 'zen.spamhaus.org':
        case 'dbl.spamhaus.org':
            return `https://check.spamhaus.org/listed/?searchterm=${value}`;
        case 'bl.spamcop.net':
            return `https://www.spamcop.net/w3m?action=checkblock&ip=${value}`;
        case 'b.barracudacentral.org':
            return 'https://www.barracudacentral.org/rbl/removal-request';
        case 'psbl.surriel.com':
            return `https://psbl.org/remove?ip=${value}`;
        case 'bl.0spam.org':
            return 'https://0spam.org/';
        case 'multi.surbl.org':
            return 'https://www.surbl.org/surbl-analysis';
        case 'black.uribl.com':
        case 'multi.uribl.com':
            return 'https://admin.uribl.com/?section=lookup';
        default:
            return null;
    }
}
