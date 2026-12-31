export type LinkBlocklistListing = {
    list_name: string;
    zone: string;
    return_code?: string;
    meaning?: string;
    scope_hint?: string;
    lookup_target?: string;
};

export type LinkBlocklistIssue = {
    list_name: string;
    category: string;
    lookup_target?: string;
};

export type LinkBlocklistHostRow = {
    host: string;
    status: string;
    listings?: LinkBlocklistListing[];
    issues?: LinkBlocklistIssue[];
};

export type SeedLinkBlocklistsData =
    | { recorded: false }
    | {
          recorded: true;
          state: 'pending' | 'no_links' | 'ready';
          scanned_at?: string;
          hosts: LinkBlocklistHostRow[];
      };

type Props = { linkBlocklists: SeedLinkBlocklistsData };

const statusLabel: Record<string, string> = {
    listed: 'Listed on a blocklist',
    clean: 'Clean on all lists',
    incomplete: 'Incomplete scan',
    error: 'Scan error',
    pending: 'Scan pending',
};

function hostStatusBadge(status: string) {
    const label = statusLabel[status] ?? status;
    const tone =
        status === 'listed'
            ? 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-200'
            : status === 'incomplete' || status === 'error'
              ? 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200'
              : status === 'clean'
                ? 'bg-emerald-100 text-emerald-900 dark:bg-emerald-950 dark:text-emerald-200'
                : 'bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-300';
    return (
        <span className={`rounded px-2 py-0.5 text-xs font-medium ${tone}`} data-status={status}>
            {label}
        </span>
    );
}

export function LinkBlocklistsPanel({ linkBlocklists }: Props) {
    if (!linkBlocklists.recorded) {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link blocklists</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Link blocklist results were not recorded for this test.
                </p>
            </section>
        );
    }

    if (linkBlocklists.state === 'pending') {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link blocklists</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Checking extracted link hosts against domain and IP blocklists…
                </p>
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
        if (row.listings && row.listings.length > 0) {
            return (
                <ul className="space-y-2">
                    {row.listings.map((hit) => (
                        <li key={`${hit.list_name}-${hit.return_code ?? ''}`}>
                            <span className="font-medium text-stone-800 dark:text-stone-200">{hit.list_name}</span>
                            {hit.meaning && (
                                <span className="text-stone-600 dark:text-stone-400">
                                    {' '}
                                    — {hit.meaning}
                                    {hit.return_code ? ` (${hit.return_code})` : ''}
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
                </ul>
            );
        }
        if (row.issues && row.issues.length > 0) {
            return (
                <ul className="space-y-1 text-xs">
                    {row.issues.map((issue) => (
                        <li key={`${issue.list_name}-${issue.category}`}>
                            {issue.list_name}: {issue.category}
                        </li>
                    ))}
                </ul>
            );
        }
        return <span className="text-stone-500 dark:text-stone-400">No listings</span>;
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
                        <div className="font-mono text-sm break-all text-stone-800 dark:text-stone-200">{row.host}</div>
                        <dl className="mt-2 grid grid-cols-[minmax(0,auto)_1fr] gap-x-3 gap-y-2 text-sm">
                            <dt className="text-stone-500 dark:text-stone-400">Result</dt>
                            <dd>{hostStatusBadge(row.status)}</dd>
                            <dt className="text-stone-500 dark:text-stone-400">Listings</dt>
                            <dd className="min-w-0 text-stone-600 dark:text-stone-400">{listingsCell(row)}</dd>
                        </dl>
                    </li>
                ))}
            </ul>
            <div className="mt-4 hidden overflow-x-auto sm:block">
                <table className="w-full min-w-0 text-left text-sm">
                    <thead className="text-xs uppercase tracking-wide text-stone-500 dark:text-stone-400">
                        <tr>
                            <th className="pb-2 pr-3 font-medium">Host</th>
                            <th className="pb-2 pr-3 font-medium">Result</th>
                            <th className="pb-2 font-medium">Listings</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200 dark:divide-stone-700">
                        {linkBlocklists.hosts.map((row) => (
                            <tr key={row.host}>
                                <td className="max-w-md py-2 pr-3 align-top font-mono break-all text-stone-800 dark:text-stone-200">
                                    {row.host}
                                </td>
                                <td className="py-2 pr-3 align-top">{hostStatusBadge(row.status)}</td>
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
