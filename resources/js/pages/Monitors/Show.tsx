import { Form, Link } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, useSyncExternalStore, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import EditorDialog from '../../components/EditorDialog';
import TimeCell, { Time } from '../../components/TimeCell';
import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';
import { displayName } from '../../displayName';

type GroupOption = { id: number; name: string };

type Monitor = {
    id: number;
    label: string;
    address?: string;
    domain?: string;
    last_status: string;
    groups?: GroupOption[];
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

type DNSHealthMXHost = { host: string; priority: number };

type DNSHealthMXFallbackFamily = {
    state: 'present' | 'absent' | 'unchecked';
    addrs?: string[];
};

type DNSHealthMXFallback = {
    a: DNSHealthMXFallbackFamily;
    aaaa: DNSHealthMXFallbackFamily;
};

type DNSHealthMX = {
    status: string;
    reason?: string;
    records?: DNSHealthMXHost[];
    fallback?: DNSHealthMXFallback;
};

const mxAddRecordsHint = ' Add MX records for your mail provider, or a null MX if this domain should not receive mail.';

const mxFallbackUnknownText =
    "No MX records. We couldn't check whether this domain has an A or AAAA record, so we can't tell if senders can deliver mail. We'll retry on the next check.";

const mxNoneUnrecognizedText = 'No MX records were found. Choose Check now to update this result.';

const mxInvalidNullMXText =
    'Remove the null MX to receive mail through your regular mail servers, or keep only the null MX with priority 0 if this domain accepts no mail.';

type DNSHealth = {
    checked_at: string;
    checks: {
        mx: DNSHealthMX;
    };
};

type ReverseDNSPtrLine = { name: string; detail: string };

type ReverseDNS = {
    checked_at: string;
    status: string;
    label: string;
    detail: string;
    partial_note?: string;
    partial_checked_names?: string[];
    partial_unchecked_names?: string[];
    partial_footer?: string;
    ptr_caveat?: string;
    names?: string[];
    confirmed?: string;
    ptr_lines?: ReverseDNSPtrLine[];
    truncated?: boolean;
};

const mxStatusBadgeLabels: Record<string, string> = {
    ok: 'Mail servers found',
    none: 'No MX records',
    null_mx: "Doesn't accept mail",
    error: "Couldn't check",
};

const reverseDNSStatusBadgeLabels: Record<string, string> = {
    forward_confirmed: 'Reverse DNS confirmed',
    missing: 'No reverse DNS (PTR) record',
    mismatch: 'Reverse DNS does not match this IP',
    error: "Couldn't check reverse DNS",
    skipped: 'Not checked: not a public sending IP',
};

type Props = {
    kind: 'ip' | 'domain';
    monitor: Monitor;
    groups?: GroupOption[];
    checks: Check[];
    listings?: Listing[];
    dns_health?: DNSHealth | null;
    reverse_dns?: ReverseDNS | null;
};

const headClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
const cellClass =
    'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm dark:border-white/5';
const linkClass =
    'text-stone-500 hover:text-stone-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-400 dark:hover:text-stone-200';

export default function Show({
    kind,
    monitor,
    groups = [],
    checks,
    listings = [],
    dns_health = null,
    reverse_dns = null,
}: Props) {
    const target = kind === 'ip' ? monitor.address : monitor.domain;
    const base = kind === 'ip' ? `/monitored-ips/${monitor.id}` : `/monitored-domains/${monitor.id}`;
    const watched = kind === 'ip' ? 'IP' : 'domain';
    const memberIDs = new Set((monitor.groups ?? []).map((group) => group.id));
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
    const columns = useLookupColumns();

    return (
        <div className="flex flex-col gap-10">
            <header className="flex flex-col gap-3">
                <p className="text-base sm:text-sm">
                    <Link href={kind === 'ip' ? '/monitored-ips' : '/monitored-domains'} className={linkClass}>
                        {kind === 'ip' ? 'IP addresses' : 'Domains'}
                    </Link>
                </p>
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex min-w-0 flex-col gap-2">
                        <div className="flex min-w-0 flex-wrap items-center gap-3">
                            <h1 className="font-serif text-3xl tracking-tight text-balance">{target}</h1>
                            {monitor.label && (
                                <p className="rounded-full bg-stone-100 px-2.5 py-0.5 text-base font-medium text-stone-700 sm:text-sm dark:bg-stone-800 dark:text-stone-300">
                                    {displayName(monitor.label)}
                                </p>
                            )}
                        </div>
                        <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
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
                                    className={`pointer-events-none absolute top-[calc(100%+--spacing(2))] right-0 z-10 rounded-md bg-stone-900 px-2.5 py-1.5 text-white shadow-lg dark:bg-stone-100 dark:text-stone-900 dark:shadow-none ${checkedOpen ? 'opacity-100' : 'opacity-0'}`}
                                >
                                    <p className="text-base whitespace-nowrap sm:text-sm">Last checked {lastChecked}</p>
                                </div>
                            )}
                        </span>
                        <EditorDialog title={`Edit ${watched}`} action={base}>
                            {({ errors }) => (
                                <>
                                    <label className="block text-sm">
                                        <span className="font-medium text-stone-700 dark:text-stone-300">Label</span>
                                        <input
                                            key={monitor.label}
                                            name="label"
                                            defaultValue={displayName(monitor.label)}
                                            aria-invalid={errors.label ? true : undefined}
                                            className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                        />
                                        {errors.label && (
                                            <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                                {errors.label}
                                            </span>
                                        )}
                                    </label>
                                    <fieldset className="mt-4">
                                        <legend className="text-sm font-medium text-stone-700 dark:text-stone-300">
                                            Groups
                                        </legend>
                                        {groups.length === 0 ? (
                                            <p className="mt-1 text-sm text-stone-600 dark:text-stone-400">
                                                No groups yet.{' '}
                                                <Link
                                                    href="/groups"
                                                    className="underline hover:text-stone-800 dark:hover:text-stone-200"
                                                >
                                                    Create one
                                                </Link>
                                                .
                                            </p>
                                        ) : (
                                            <ul
                                                key={[...memberIDs].sort((a, b) => a - b).join(',')}
                                                className="mt-2 max-h-48 space-y-1 overflow-y-auto"
                                            >
                                                {groups.map((group) => (
                                                    <li key={group.id}>
                                                        <label className="flex items-center gap-2 text-sm">
                                                            <input
                                                                type="checkbox"
                                                                name="group_id[]"
                                                                value={group.id}
                                                                defaultChecked={memberIDs.has(group.id)}
                                                            />
                                                            {displayName(group.name)}
                                                        </label>
                                                    </li>
                                                ))}
                                            </ul>
                                        )}
                                    </fieldset>
                                </>
                            )}
                        </EditorDialog>
                        <ConfirmDelete action={base} title={`Remove ${target}?`}>
                            <p>Blocklist checks for this {watched} stop, and it leaves its groups.</p>
                        </ConfirmDelete>
                        <Form action={`${base}/checks`} method="post">
                            <button
                                type="submit"
                                className="rounded-md bg-stone-900 px-3 py-2 text-sm text-white hover:bg-stone-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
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

            {kind === 'domain' && <DNSHealthSection dnsHealth={dns_health} />}
            {kind === 'ip' && <ReverseDNSSection reverseDNS={reverse_dns} />}

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <div className="flex items-center justify-between gap-4">
                        <h2 className="font-serif text-2xl tracking-tight text-balance">Latest lookups</h2>
                        {results.length > 0 && (
                            <ColumnMenu columns={lookupColumns} hidden={columns.hidden} onToggle={columns.toggle} />
                        )}
                    </div>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        The newest lookup on each list. Hits and failures come first.
                    </p>
                </div>
                {results.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No checks yet.
                    </p>
                ) : (
                    <DataTable>
                        <thead>
                            <tr>
                                <th className={headClass}>List</th>
                                {columns.visible('zone') && <th className={headClass}>Zone</th>}
                                {columns.visible('code') && <th className={headClass}>Code</th>}
                                {columns.visible('note') && <th className={headClass}>Note</th>}
                                {columns.visible('result') && <th className={headClass}>Result</th>}
                                {columns.visible('delist') && <th className={`${headClass} text-right`}>Delist</th>}
                            </tr>
                        </thead>
                        <tbody>
                            {results.map((check) => (
                                <tr key={check.id}>
                                    <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                        {check.blocklist?.name ?? 'List'}
                                    </td>
                                    {columns.visible('zone') && (
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {check.blocklist?.zone}
                                        </td>
                                    )}
                                    {columns.visible('code') && (
                                        <td className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}>
                                            {check.return_code ?? ''}
                                        </td>
                                    )}
                                    {columns.visible('note') && (
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {check.note ?? ''}
                                        </td>
                                    )}
                                    {columns.visible('result') && (
                                        <td className={cellClass}>
                                            <Status value={check.status} />
                                        </td>
                                    )}
                                    {columns.visible('delist') && (
                                        <td className={`${cellClass} text-right`}>
                                            {check.status === 'listed' && (
                                                <Delist url={check.blocklist?.delist_url} target={target} />
                                            )}
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </DataTable>
                )}
            </section>

            {checks.length > 0 && (
                <section className="flex flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <div className="flex items-center justify-between gap-4">
                            <h2 className="font-serif text-2xl tracking-tight text-balance">History</h2>
                            {listings.length > 0 && (
                                <ColumnMenu
                                    columns={historyColumns}
                                    hidden={columns.hidden}
                                    onToggle={columns.toggle}
                                />
                            )}
                        </div>
                        <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                            One row for each stretch on a blocklist.
                        </p>
                    </div>
                    {listings.length === 0 ? (
                        <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                            This {watched} has not been listed.
                        </p>
                    ) : (
                        <DataTable>
                            <thead>
                                <tr>
                                    <th className={headClass}>List</th>
                                    {columns.visible('zone') && <th className={headClass}>Zone</th>}
                                    {columns.visible('code') && <th className={headClass}>Code</th>}
                                    {columns.visible('note') && <th className={headClass}>Note</th>}
                                    {columns.visible('from') && <th className={headClass}>From</th>}
                                    {columns.visible('until') && <th className={headClass}>Until</th>}
                                    {columns.visible('delist') && <th className={`${headClass} text-right`}>Delist</th>}
                                </tr>
                            </thead>
                            <tbody>
                                {listings.map((listing) => (
                                    <tr key={`${listing.name}-${listing.started_at}`}>
                                        <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                            {listing.name}
                                        </td>
                                        {columns.visible('zone') && (
                                            <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                                {listing.zone}
                                            </td>
                                        )}
                                        {columns.visible('code') && (
                                            <td
                                                className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}
                                            >
                                                {listing.return_code ?? ''}
                                            </td>
                                        )}
                                        {columns.visible('note') && (
                                            <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                                {listing.note ?? ''}
                                            </td>
                                        )}
                                        {columns.visible('from') && (
                                            <TimeCell
                                                value={listing.started_at}
                                                className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}
                                            />
                                        )}
                                        {columns.visible('until') &&
                                            (listing.ended_at ? (
                                                <TimeCell
                                                    value={listing.ended_at}
                                                    prefix="until"
                                                    className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}
                                                />
                                            ) : (
                                                <td
                                                    className={`${cellClass} text-red-700 tabular-nums dark:text-red-300`}
                                                >
                                                    still listed
                                                </td>
                                            ))}
                                        {columns.visible('delist') && (
                                            <td className={`${cellClass} text-right`}>
                                                {!listing.ended_at && (
                                                    <Delist url={listing.delist_url} target={target} />
                                                )}
                                            </td>
                                        )}
                                    </tr>
                                ))}
                            </tbody>
                        </DataTable>
                    )}
                    {lastCheckedAt && (
                        <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                            Last checked <Time value={lastCheckedAt} />
                        </p>
                    )}
                </section>
            )}
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);

function ReverseDNSSection({ reverseDNS }: { reverseDNS: ReverseDNS | null }) {
    const intro = 'Checked automatically every 30 minutes and when you choose Check now.';

    if (!reverseDNS) {
        return (
            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl tracking-tight text-balance">Reverse DNS</h2>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        {intro}
                    </p>
                </div>
                <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                    No reverse DNS check yet. Choose Check now to run one.
                </p>
            </section>
        );
    }

    const badgeLabel = reverseDNSStatusBadgeLabels[reverseDNS.status] ?? reverseDNS.label;

    return (
        <section className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
                <h2 className="font-serif text-2xl tracking-tight text-balance">Reverse DNS</h2>
                <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                    {intro}
                </p>
            </div>
            <div className="flex min-w-0 flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <Status value={reverseDNS.status} label={badgeLabel} />
                    <p className="shrink-0 text-base text-stone-500 sm:text-sm dark:text-stone-400">
                        Checked <Time value={reverseDNS.checked_at} />
                    </p>
                </div>
                {reverseDNS.detail && (
                    <p className="min-w-0 max-w-full text-base/7 break-words text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        {reverseDNS.detail}
                    </p>
                )}
                {(reverseDNS.partial_checked_names?.length ?? 0) > 0 ? (
                    <PartialPTRNamesNote reverseDNS={reverseDNS} />
                ) : (
                    reverseDNS.partial_note && (
                        <p className="min-w-0 max-w-full text-base/7 break-words text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                            {reverseDNS.partial_note}
                        </p>
                    )
                )}
                {reverseDNS.ptr_caveat && (
                    <p className="mt-3 text-base/7 text-pretty text-amber-800 sm:text-sm/6 dark:text-amber-200/90">
                        {reverseDNS.ptr_caveat}
                    </p>
                )}
                {reverseDNS.ptr_lines && reverseDNS.ptr_lines.length > 0 && (
                    <PtrNamesList lines={reverseDNS.ptr_lines} />
                )}
            </div>
        </section>
    );
}

function PartialPTRNamesNote({ reverseDNS }: { reverseDNS: ReverseDNS }) {
    const checked = reverseDNS.partial_checked_names ?? [];
    const unchecked = reverseDNS.partial_unchecked_names ?? [];
    const chipClass =
        'inline-block max-w-full rounded-md bg-stone-100 px-2 py-0.5 font-mono text-sm whitespace-nowrap text-stone-800 dark:bg-white/10 dark:text-stone-100';
    return (
        <div className="flex min-w-0 max-w-full flex-col gap-2 text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
            <p>We checked these PTR names:</p>
            <ul className="flex min-w-0 flex-col gap-1.5">
                {checked.map((name) => (
                    <li key={`c-${name}`} className="min-w-0">
                        <span className={chipClass}>{name}</span>
                    </li>
                ))}
            </ul>
            {unchecked.length > 0 && (
                <>
                    <p className="mt-1">We did not check:</p>
                    <ul className="flex min-w-0 flex-col gap-1.5">
                        {unchecked.map((name) => (
                            <li key={`u-${name}`} className="min-w-0">
                                <span className={chipClass}>{name}</span>
                            </li>
                        ))}
                    </ul>
                </>
            )}
            {reverseDNS.partial_footer && <p>{reverseDNS.partial_footer}</p>}
        </div>
    );
}

function PtrNamesList({ lines }: { lines: ReverseDNSPtrLine[] }) {
    return (
        <>
            <ul className="flex min-w-0 flex-col gap-3 sm:hidden">
                {lines.map((line) => (
                    <li
                        key={line.name}
                        className="min-w-0 rounded-lg border border-stone-950/10 px-4 py-3 dark:border-white/10"
                    >
                        <p className="text-sm text-stone-500 dark:text-stone-400">PTR name</p>
                        <p className="mt-0.5 min-w-0 [overflow-wrap:anywhere] break-words font-medium whitespace-normal text-stone-900 dark:text-stone-100">
                            {line.name}
                        </p>
                        <p className="mt-2 min-w-0 [overflow-wrap:anywhere] break-words text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                            {line.detail}
                        </p>
                    </li>
                ))}
            </ul>
            <div className="hidden min-w-0 sm:block">
                <table className="w-full table-fixed text-left">
                    <thead>
                        <tr>
                            <th className="border-b border-stone-950/10 py-3 pr-4 text-base font-medium text-stone-900 sm:text-sm dark:border-white/10 dark:text-stone-100">
                                PTR name
                            </th>
                            <th className="border-b border-stone-950/10 py-3 pr-4 text-base font-medium text-stone-900 sm:text-sm dark:border-white/10 dark:text-stone-100">
                                Forward lookup
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {lines.map((line) => (
                            <tr key={line.name}>
                                <td className="min-w-0 border-b border-stone-950/5 py-3 pr-4 align-top text-base [overflow-wrap:anywhere] break-words whitespace-normal text-stone-900 sm:text-sm dark:border-white/5 dark:text-stone-100">
                                    {line.name}
                                </td>
                                <td className="min-w-0 border-b border-stone-950/5 py-3 pr-4 align-top text-base [overflow-wrap:anywhere] break-words whitespace-normal text-stone-600 last:pr-0 sm:text-sm dark:border-white/5 dark:text-stone-400">
                                    {line.detail}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

function fallbackPresent(family: DNSHealthMXFallbackFamily | undefined): family is DNSHealthMXFallbackFamily & {
    addrs: string[];
} {
    return family?.state === 'present' && !!family.addrs?.length;
}

function mxNodataExplanation(mx: DNSHealthMX): string {
    const fb = mx.fallback;
    if (!fb) {
        return mxNoneUnrecognizedText;
    }
    const aPresent = fallbackPresent(fb.a);
    const aaaaPresent = fallbackPresent(fb.aaaa);
    const aAbsent = fb.a.state === 'absent';
    const aaaaAbsent = fb.aaaa.state === 'absent';
    const aUnchecked = fb.a.state === 'unchecked';
    const aaaaUnchecked = fb.aaaa.state === 'unchecked';

    if (aAbsent && aaaaAbsent) {
        return `No MX records and there's no A or AAAA record either, so mail can't be delivered.${mxAddRecordsHint}`;
    }
    if (aUnchecked && aaaaUnchecked) {
        return mxFallbackUnknownText;
    }
    if ((aUnchecked && aaaaAbsent && !aaaaPresent) || (aaaaUnchecked && aAbsent && !aPresent)) {
        return mxFallbackUnknownText;
    }
    if (aPresent && aaaaUnchecked) {
        const addrs = fb.a.addrs!.join(', ');
        return `No MX records. Mail may fall back to this domain's A record (${addrs}). We couldn't check whether this domain has an AAAA record.${mxAddRecordsHint}`;
    }
    if (aaaaPresent && aUnchecked) {
        const addrs = fb.aaaa.addrs!.join(', ');
        return `No MX records. Mail may fall back to this domain's AAAA record (${addrs}). We couldn't check whether this domain has an A record.${mxAddRecordsHint}`;
    }
    if (aPresent && aaaaPresent) {
        return `No MX records. Mail may fall back to this domain's A record (${fb.a.addrs!.join(', ')}) and AAAA record (${fb.aaaa.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    if (aPresent && aaaaAbsent) {
        return `No MX records. Mail falls back to this domain's A record (${fb.a.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    if (aaaaPresent && aAbsent) {
        return `No MX records. Mail falls back to this domain's AAAA record (${fb.aaaa.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    return mxFallbackUnknownText;
}

function mxBadgeLabel(mx: DNSHealthMX): string {
    if (mx.status === 'error' && (mx.reason === 'mixed_null_mx' || mx.reason === 'invalid_null_mx')) {
        return 'Invalid MX records';
    }
    return mxStatusBadgeLabels[mx.status] ?? mx.status;
}

function mxExplanation(mx: DNSHealthMX): string | null {
    if (mx.status === 'ok') {
        return 'Mail to this domain goes to the lowest priority number first.';
    }
    if (mx.status === 'null_mx') {
        return "This domain says it accepts no mail. If that's intentional, nothing to do. If you send from it or expect replies or bounces, replace it with your provider's MX records.";
    }
    if (mx.status === 'none' && mx.reason === 'nxdomain') {
        return "This domain doesn't exist in DNS. Check the spelling and registration.";
    }
    if (mx.status === 'none' && mx.reason === 'nodata') {
        return mxNodataExplanation(mx);
    }
    if (mx.status === 'none' && !mx.reason) {
        return mxNoneUnrecognizedText;
    }
    if (mx.status === 'error') {
        if (mx.reason === 'mixed_null_mx' || mx.reason === 'invalid_null_mx') {
            return mxInvalidNullMXText;
        }
        return "Couldn't check MX records (DNS lookup failed or timed out). We'll retry on the next check.";
    }
    if (!mxStatusBadgeLabels[mx.status]) {
        return mxNoneUnrecognizedText;
    }
    return null;
}

function DNSHealthSection({ dnsHealth }: { dnsHealth: DNSHealth | null }) {
    const intro = 'Checked automatically every 30 minutes and when you choose Check now.';

    if (!dnsHealth) {
        return (
            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl tracking-tight text-balance">DNS health</h2>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        {intro}
                    </p>
                </div>
                <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                    No DNS health check yet.
                </p>
            </section>
        );
    }

    const mx = dnsHealth.checks.mx;
    const detailText = mxExplanation(mx);

    return (
        <section className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
                <h2 className="font-serif text-2xl tracking-tight text-balance">DNS health</h2>
                <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                    {intro}
                </p>
            </div>
            <div className="flex flex-col gap-3">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="flex flex-wrap items-center gap-2">
                        <h3 className="text-base font-medium text-stone-900 sm:text-sm dark:text-stone-100">
                            Mail servers (MX)
                        </h3>
                        <Status value={mx.status} label={mxBadgeLabel(mx)} />
                    </div>
                    <p className="text-base text-stone-500 sm:text-sm dark:text-stone-400">
                        Checked <Time value={dnsHealth.checked_at} />
                    </p>
                </div>
                {detailText && (
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        {detailText}
                    </p>
                )}
                {mx.status === 'ok' && mx.records && mx.records.length > 0 && <MxRecordsTable records={mx.records} />}
            </div>
        </section>
    );
}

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
            <p className="truncate text-base text-stone-500 sm:text-sm dark:text-stone-400">{label}</p>
            <p
                className={`truncate font-serif text-3xl tabular-nums tracking-tight sm:text-2xl ${alertValue ? 'text-red-700 dark:text-red-300' : ''}`}
            >
                {value.toLocaleString('en-US')}
            </p>
            <p className="truncate text-base text-stone-500 sm:text-sm dark:text-stone-400">{detail}</p>
        </div>
    );
}

function MxRecordsTable({ records }: { records: DNSHealthMXHost[] }) {
    const mxHeadClass =
        'border-b border-stone-950/10 py-3 pr-4 text-base font-medium text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
    const mxHostCell =
        'min-w-0 border-b border-stone-950/5 py-3 pr-4 text-base font-medium break-all whitespace-normal text-stone-900 last:pr-0 sm:text-sm dark:border-white/5 dark:text-stone-100';
    const mxPriorityCell =
        'w-20 border-b border-stone-950/5 py-3 pr-0 text-right text-base whitespace-nowrap text-stone-600 tabular-nums sm:text-sm dark:border-white/5 dark:text-stone-400';

    return (
        <>
            <ul className="flex min-w-0 flex-col gap-3 sm:hidden">
                {records.map((row) => (
                    <li
                        key={`${row.priority}-${row.host}`}
                        className="min-w-0 rounded-lg border border-stone-950/10 px-4 py-3 dark:border-white/10"
                    >
                        <p className="text-sm text-stone-500 dark:text-stone-400">Host</p>
                        <p className="mt-0.5 min-w-0 font-medium break-all text-stone-900 dark:text-stone-100">
                            {row.host}
                        </p>
                        <p className="mt-3 text-sm text-stone-500 dark:text-stone-400">Priority</p>
                        <p className="mt-0.5 tabular-nums text-stone-900 dark:text-stone-100">{row.priority}</p>
                    </li>
                ))}
            </ul>
            <div className="hidden min-w-0 sm:block">
                <table className="w-full table-fixed text-left">
                    <colgroup>
                        <col />
                        <col className="w-24" />
                    </colgroup>
                    <thead>
                        <tr>
                            <th className={mxHeadClass}>Host</th>
                            <th className={`${mxHeadClass} text-right`}>Priority</th>
                        </tr>
                    </thead>
                    <tbody>
                        {records.map((row) => (
                            <tr key={`${row.priority}-${row.host}`}>
                                <td className={mxHostCell}>{row.host}</td>
                                <td className={mxPriorityCell}>{row.priority}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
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
            className="relative inline-flex rounded-md border border-stone-950/10 px-2.5 py-1 text-stone-800 hover:bg-stone-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:border-white/10 dark:text-stone-200 dark:hover:bg-stone-800"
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

const lookupColumnIds = ['zone', 'code', 'note', 'result', 'from', 'until', 'delist'] as const;
type LookupColumn = (typeof lookupColumnIds)[number];
const knownColumns = new Set<string>(lookupColumnIds);
const defaultHidden = 'code';
const columnStorageKey = 'lookup-columns';

const lookupColumns: { id: LookupColumn; label: string }[] = [
    { id: 'zone', label: 'Zone' },
    { id: 'code', label: 'Code' },
    { id: 'note', label: 'Note' },
    { id: 'result', label: 'Result' },
    { id: 'delist', label: 'Delist' },
];

const historyColumns: { id: LookupColumn; label: string }[] = [
    { id: 'zone', label: 'Zone' },
    { id: 'code', label: 'Code' },
    { id: 'note', label: 'Note' },
    { id: 'from', label: 'From' },
    { id: 'until', label: 'Until' },
    { id: 'delist', label: 'Delist' },
];

const columnListeners = new Set<() => void>();

function readHiddenColumns() {
    if (typeof localStorage === 'undefined') return defaultHidden;
    try {
        const raw = localStorage.getItem(columnStorageKey);
        if (raw == null) return defaultHidden;
        const parsed: unknown = JSON.parse(raw);
        if (!Array.isArray(parsed)) return defaultHidden;
        return parsed
            .filter((item): item is string => typeof item === 'string' && knownColumns.has(item))
            .sort()
            .join(',');
    } catch {
        return defaultHidden;
    }
}

function subscribeToColumns(listener: () => void) {
    columnListeners.add(listener);
    return () => columnListeners.delete(listener);
}

function writeHiddenColumns(hidden: string) {
    localStorage.setItem(columnStorageKey, JSON.stringify(hidden ? hidden.split(',') : []));
    columnListeners.forEach((listener) => listener());
}

function useLookupColumns() {
    const hidden = useSyncExternalStore(subscribeToColumns, readHiddenColumns, () => defaultHidden);
    const names = hidden ? hidden.split(',') : [];
    return {
        hidden,
        visible: (id: LookupColumn) => !names.includes(id),
        toggle: (id: LookupColumn, shown: boolean) => {
            const current = readHiddenColumns();
            const next = new Set(current ? current.split(',') : []);
            if (shown) next.delete(id);
            else next.add(id);
            writeHiddenColumns([...next].sort().join(','));
        },
    };
}

function ColumnMenu({
    columns,
    hidden,
    onToggle,
}: {
    columns: { id: LookupColumn; label: string }[];
    hidden: string;
    onToggle: (id: LookupColumn, shown: boolean) => void;
}) {
    const [open, setOpen] = useState(false);
    const root = useRef<HTMLDivElement>(null);
    const menuId = useId();
    const hiddenNames = new Set(hidden ? hidden.split(',') : []);

    useEffect(() => {
        if (!open) return;
        const onPointer = (event: MouseEvent) => {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        };
        const onKey = (event: KeyboardEvent) => {
            if (event.key === 'Escape') setOpen(false);
        };
        document.addEventListener('mousedown', onPointer);
        document.addEventListener('keydown', onKey);
        return () => {
            document.removeEventListener('mousedown', onPointer);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    return (
        <div ref={root} className="relative shrink-0">
            <button
                type="button"
                aria-expanded={open}
                aria-controls={menuId}
                onClick={() => setOpen((value) => !value)}
                className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
            >
                Columns
            </button>
            {open && (
                <ul
                    id={menuId}
                    className="absolute top-full right-0 z-20 mt-1 w-44 rounded-md border border-stone-200 bg-white p-1 shadow-lg dark:border-stone-800 dark:bg-stone-900 dark:shadow-none dark:inset-ring dark:inset-ring-white/5"
                >
                    {columns.map((column) => (
                        <li key={column.id}>
                            <label className="flex items-center gap-2 rounded px-2 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:text-stone-200 dark:hover:bg-stone-800">
                                <input
                                    type="checkbox"
                                    checked={!hiddenNames.has(column.id)}
                                    onChange={(event) => onToggle(column.id, event.target.checked)}
                                />
                                {column.label}
                            </label>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
