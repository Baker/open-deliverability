import { usePoll } from '@inertiajs/react';
import { Fragment, useEffect, type ReactNode } from 'react';

const ipv4Host = /^(?:\d{1,3}\.){3}\d{1,3}$/;

function hostStaysOnOneLine(host: string) {
    return ipv4Host.test(host) || host.includes(':');
}

/** Prefer breaks at label separators; never use break-all (that splits IPv4 mid-octet). */
function HostLabel({ host }: { host: string }) {
    if (hostStaysOnOneLine(host)) {
        return <span className="whitespace-nowrap">{host}</span>;
    }
    const parts = host.split(/([.-])/);
    return (
        <span className="inline-block min-w-[min(max-content,28rem)] [overflow-wrap:anywhere] break-normal">
            {parts.map((part, index) => (
                <Fragment key={`${index}-${part}`}>
                    {part}
                    {(part === '.' || part === '-') && <wbr />}
                </Fragment>
            ))}
        </span>
    );
}

export type LinkBlocklistListing = {
    list_name: string;
    zone: string;
    return_code?: string;
    meaning?: string;
    scope_hint?: string;
    lookup_target?: string;
    delist_url?: string;
};

export type LinkBlocklistIssue = {
    list_name: string;
    category: string;
    lookup_target?: string;
};

export type LinkBlocklistPolicyNote = {
    list_name: string;
    message: string;
};

export type LinkBlocklistHostRow = {
    host: string;
    status: string;
    listings?: LinkBlocklistListing[];
    policy_notes?: LinkBlocklistPolicyNote[];
    issues?: LinkBlocklistIssue[];
    next_steps?: string[];
    not_checked_message?: string;
    clean_count?: number;
};

export type SeedLinkBlocklistsData =
    | { recorded: false }
    | {
          recorded: true;
          state: 'pending' | 'pending_stale' | 'no_links' | 'ready';
          scanned_at?: string;
          reload_hint?: boolean;
          section_next_steps?: string[];
          hosts: LinkBlocklistHostRow[];
      };

type Props = { linkBlocklists: SeedLinkBlocklistsData };

function delistHref(url?: string, target?: string) {
    if (!url || !target) return null;
    return url.replaceAll('{target}', encodeURIComponent(target));
}

function DelistLink({ url, host }: { url?: string; host: string }) {
    const href = delistHref(url, host);
    if (!href) return null;
    return (
        <a
            href={href}
            target="_blank"
            rel="noreferrer"
            className="text-stone-600 underline decoration-stone-400 underline-offset-2 hover:text-stone-900 dark:text-stone-400 dark:hover:text-stone-200"
        >
            Delist
        </a>
    );
}

const statusLabel: Record<string, string> = {
    listed: 'Listed on a blocklist',
    listed_broader: 'Listed on broader lists',
    clean: 'Clean on all lists',
    not_checked: 'Not checked',
    incomplete: 'Incomplete scan',
    error: 'Scan error',
    pending: 'Scan pending',
    pending_stale: 'Scan error',
};

function hostStatusBadge(status: string) {
    const label = statusLabel[status] ?? status;
    const tone =
        status === 'listed'
            ? 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-200'
            : status === 'listed_broader'
              ? 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200'
              : status === 'incomplete' || status === 'error' || status === 'pending_stale'
                ? 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200'
                : status === 'clean'
                  ? 'bg-emerald-100 text-emerald-900 dark:bg-emerald-950 dark:text-emerald-200'
                  : 'bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-300';
    return (
        <span className={`whitespace-nowrap rounded px-2 py-0.5 text-xs font-medium ${tone}`} data-status={status}>
            {label}
        </span>
    );
}

function listingMeaningLine(hit: LinkBlocklistListing) {
    const code = hit.return_code?.trim() ?? '';
    const meaning = hit.meaning?.trim() ?? '';
    if (meaning && meaning !== code) {
        return (
            <span className="text-stone-600 dark:text-stone-400">
                {' '}
                — {meaning}
                {code ? ` (${code})` : ''}
            </span>
        );
    }
    if (meaning) {
        return <span className="text-stone-600 dark:text-stone-400"> — {meaning}</span>;
    }
    if (code) {
        return <span className="text-stone-600 dark:text-stone-400"> ({code})</span>;
    }
    return null;
}

function NextSteps({ steps }: { steps?: string[] }) {
    if (!steps?.length) return null;
    return (
        <ul className="mt-2 list-disc space-y-1 pl-4 text-xs text-stone-600 dark:text-stone-400">
            {steps.map((step) => (
                <li key={step}>{step}</li>
            ))}
        </ul>
    );
}

export function LinkBlocklistsPanel({ linkBlocklists }: Props) {
    const shouldPoll =
        linkBlocklists.recorded &&
        'reload_hint' in linkBlocklists &&
        linkBlocklists.reload_hint &&
        (linkBlocklists.state === 'pending' || linkBlocklists.state === 'pending_stale');
    const { start, stop } = usePoll(2000, { only: ['link_blocklists'] }, { autoStart: false });
    useEffect(() => {
        if (shouldPoll) start();
        else stop();
        return () => stop();
    }, [shouldPoll, start, stop]);

    if (!linkBlocklists.recorded) {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link blocklists</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Link blocklist results were not recorded for this test.
                </p>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Send a new test to record link blocklists on future messages.
                </p>
            </section>
        );
    }

    if (linkBlocklists.state === 'pending' || linkBlocklists.state === 'pending_stale') {
        const stale = linkBlocklists.state === 'pending_stale';
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link blocklists</h3>
                {stale ? (
                    <>
                        <p className="mt-2 text-sm text-amber-800 dark:text-amber-200">
                            Link blocklist check did not finish. Send a new test to check again.
                        </p>
                        <NextSteps steps={linkBlocklists.section_next_steps} />
                    </>
                ) : (
                    <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                        Checking extracted link hosts against domain and IP blocklists… This page updates automatically
                        when results are ready.
                    </p>
                )}
            </section>
        );
    }

    if (linkBlocklists.state === 'no_links') {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link blocklists</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">No links to check</p>
            </section>
        );
    }

    function listingsCell(row: LinkBlocklistHostRow) {
        const blocks: ReactNode[] = [];
        if (row.listings && row.listings.length > 0) {
            blocks.push(
                <ul key="listings" className="space-y-2">
                    {row.listings.map((hit) => (
                        <li key={`${hit.list_name}-${hit.return_code ?? ''}`}>
                            <span className="font-medium text-stone-800 dark:text-stone-200">{hit.list_name}</span>
                            {listingMeaningLine(hit)}
                            {hit.delist_url && (
                                <span className="ml-2 text-xs">
                                    <DelistLink url={hit.delist_url} host={row.host} />
                                </span>
                            )}
                            {hit.scope_hint && (
                                <p className="mt-0.5 text-xs text-stone-500 dark:text-stone-400">{hit.scope_hint}</p>
                            )}
                            {hit.lookup_target && (
                                <p className="mt-0.5 text-xs text-stone-500 dark:text-stone-400">
                                    Via registrable domain {hit.lookup_target}
                                </p>
                            )}
                        </li>
                    ))}
                </ul>,
            );
        }
        if (row.policy_notes && row.policy_notes.length > 0) {
            blocks.push(
                <ul key="policy" className={`space-y-2 ${blocks.length ? 'mt-2' : ''}`}>
                    {row.policy_notes.map((note) => (
                        <li key={note.list_name || note.message} className="text-sm text-stone-600 dark:text-stone-400">
                            {note.list_name && (
                                <span className="font-medium text-stone-800 dark:text-stone-200">{note.list_name}</span>
                            )}
                            {note.list_name ? ' — ' : ''}
                            {note.message}
                        </li>
                    ))}
                </ul>,
            );
        }
        if (row.issues && row.issues.length > 0) {
            blocks.push(
                <ul key="issues" className={`space-y-1 text-xs ${blocks.length ? 'mt-2' : ''}`}>
                    {row.issues.map((issue) => (
                        <li key={`${issue.list_name}-${issue.category}`}>
                            {issue.list_name}: {issue.category}
                        </li>
                    ))}
                </ul>,
            );
        }
        if (blocks.length === 0) {
            return <span className="text-stone-500 dark:text-stone-400">No listings</span>;
        }
        return <>{blocks}</>;
    }

    function hostExtra(row: LinkBlocklistHostRow) {
        if (row.status === 'not_checked' && row.not_checked_message) {
            return <p className="mt-1 text-xs text-stone-600 dark:text-stone-400">{row.not_checked_message}</p>;
        }
        return <NextSteps steps={row.next_steps} />;
    }

    return (
        <section className="mt-6 w-full min-w-0 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">Link blocklists</h3>
            <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">
                Each extracted host is checked once against every enabled domain list, including its registrable domain
                when different. Public IP link targets use the enabled IP lists. List names follow the catalog; broader
                lists such as UCEPROTECT Level 2 or 3 are labeled accordingly.
            </p>
            <ul className="mt-4 divide-y divide-stone-200 sm:hidden dark:divide-stone-700">
                {linkBlocklists.hosts.map((row) => (
                    <li key={row.host} className="py-3 first:pt-0">
                        <div className="font-mono text-sm text-stone-800 dark:text-stone-200">
                            <HostLabel host={row.host} />
                        </div>
                        <dl className="mt-2 grid grid-cols-[minmax(0,auto)_1fr] gap-x-3 gap-y-2 text-sm">
                            <dt className="text-stone-500 dark:text-stone-400">Result</dt>
                            <dd>
                                {hostStatusBadge(row.status)}
                                {hostExtra(row)}
                            </dd>
                            <dt className="text-stone-500 dark:text-stone-400">Listings</dt>
                            <dd className="min-w-0 text-stone-600 dark:text-stone-400">{listingsCell(row)}</dd>
                        </dl>
                    </li>
                ))}
            </ul>
            <div className="mt-4 hidden overflow-x-auto sm:block">
                <table className="w-full min-w-0 table-auto text-left text-sm">
                    <thead className="text-xs uppercase tracking-wide text-stone-500 dark:text-stone-400">
                        <tr>
                            <th className="w-max max-w-[min(100%,28rem)] pb-2 pr-3 font-medium">Host</th>
                            <th className="min-w-[10rem] pb-2 pr-3 font-medium">Result</th>
                            <th className="pb-2 font-medium">Listings</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200 dark:divide-stone-700">
                        {linkBlocklists.hosts.map((row) => (
                            <tr key={row.host}>
                                <td className="w-max max-w-[min(100%,28rem)] py-2 pr-3 align-top font-mono text-stone-800 dark:text-stone-200">
                                    <HostLabel host={row.host} />
                                </td>
                                <td className="min-w-[10rem] py-2 pr-3 align-top">
                                    {hostStatusBadge(row.status)}
                                    {hostExtra(row)}
                                </td>
                                <td className="py-2 align-top text-stone-600 dark:text-stone-400">
                                    {listingsCell(row)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}
