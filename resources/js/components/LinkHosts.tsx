export type SeedLinkHostRow = {
    host: string;
    count: number;
    is_ip: boolean;
    same_org_as_from: boolean;
};

export type SeedLinkHostsData =
    | { recorded: false }
    | {
          recorded: true;
          hosts: SeedLinkHostRow[];
          omitted: number;
      };

type Props = {
    linkHosts: SeedLinkHostsData;
    fromDomain?: string;
    fromDomainUnicode?: string;
};

function fromDomainSummaryLabel(fromDomain?: string, fromDomainUnicode?: string): string | undefined {
    if (fromDomainUnicode && fromDomain) {
        return `${fromDomainUnicode} (${fromDomain})`;
    }
    return fromDomain;
}

export function linkHostsSummary(
    linkHosts: Extract<SeedLinkHostsData, { recorded: true }>,
    fromDomain?: string,
    fromDomainUnicode?: string,
): string {
    const total = linkHosts.hosts.length;
    if (total === 0) {
        return '';
    }
    let sameOrg = 0;
    let thirdParty = 0;
    for (const row of linkHosts.hosts) {
        if (row.is_ip || !row.same_org_as_from) {
            thirdParty++;
        } else {
            sameOrg++;
        }
    }
    const noun = total === 1 ? 'link host' : 'link hosts';
    const prefix = linkHosts.omitted > 0 ? `Showing ${total} link hosts` : `${total} ${noun}`;
    const parts: string[] = [];
    if (sameOrg > 0) {
        const fromLabel = fromDomainSummaryLabel(fromDomain, fromDomainUnicode);
        const label = fromLabel ? `same organization as From ${fromLabel}` : 'same organization as From';
        parts.push(`${sameOrg} ${label}`);
    }
    if (thirdParty > 0) {
        parts.push(`${thirdParty} third-party`);
    }
    return `${prefix}: ${parts.join(', ')}.`;
}

function linkHostAlignmentLabel(row: SeedLinkHostRow): string {
    if (row.is_ip) {
        return 'Third-party';
    }
    return row.same_org_as_from ? 'Same organizational domain as From' : 'Third-party';
}

export function LinkHostsPanel({ linkHosts, fromDomain, fromDomainUnicode }: Props) {
    if (!linkHosts.recorded) {
        return (
            <section className="mt-6 w-full min-w-0 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link hosts</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Link hosts were not recorded for this test.
                </p>
            </section>
        );
    }

    if (linkHosts.hosts.length === 0) {
        return (
            <section className="mt-6 w-full min-w-0 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link hosts</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">No links found</p>
            </section>
        );
    }

    const summary = linkHostsSummary(linkHosts, fromDomain, fromDomainUnicode);

    return (
        <section className="mt-6 w-full min-w-0 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">Link hosts</h3>
            <p className="mt-2 text-sm font-medium text-stone-800 dark:text-stone-200">{summary}</p>
            <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">
                Hosts extracted from plain text and HTML links in the message received at the seed MX. The host shown is
                the one in each link (click-tracking hosts such as u12345.ct.sendgrid.net appear here, not the final
                landing domain). Alignment with From is informational only.
            </p>
            {linkHosts.omitted > 0 && (
                <p className="mt-2 text-xs text-amber-700 dark:text-amber-400">
                    {linkHosts.omitted === 1
                        ? '1 more unique host was not listed.'
                        : `${linkHosts.omitted} more unique hosts were not listed.`}
                </p>
            )}
            <ul className="mt-4 divide-y divide-stone-200 sm:hidden dark:divide-stone-700">
                {linkHosts.hosts.map((row) => (
                    <li key={row.host} className="py-3 first:pt-0">
                        <div className="font-mono text-sm break-all text-stone-800 dark:text-stone-200">
                            {row.host}
                            {row.is_ip && (
                                <span className="ml-2 inline-block rounded bg-stone-200 px-1.5 py-0.5 text-[10px] font-sans font-medium uppercase tracking-wide text-stone-600 dark:bg-stone-800 dark:text-stone-300">
                                    IP
                                </span>
                            )}
                        </div>
                        <dl className="mt-2 grid grid-cols-[minmax(0,auto)_1fr] gap-x-3 gap-y-1 text-sm">
                            <dt className="text-stone-500 dark:text-stone-400">Links</dt>
                            <dd className="text-stone-600 dark:text-stone-300">{row.count}</dd>
                            <dt className="text-stone-500 dark:text-stone-400">Alignment with From</dt>
                            <dd className="text-stone-600 dark:text-stone-300">{linkHostAlignmentLabel(row)}</dd>
                        </dl>
                    </li>
                ))}
            </ul>
            <div className="mt-4 hidden overflow-x-auto sm:block">
                <table className="w-full min-w-0 text-left text-sm">
                    <thead className="text-xs uppercase tracking-wide text-stone-500 dark:text-stone-400">
                        <tr>
                            <th className="pb-2 pr-3 font-medium">Host</th>
                            <th className="w-16 pb-2 pr-3 font-medium">Links</th>
                            <th className="pb-2 font-medium">Alignment with From</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-stone-200 dark:divide-stone-700">
                        {linkHosts.hosts.map((row) => (
                            <tr key={row.host}>
                                <td className="max-w-md py-2 pr-3 font-mono break-all text-stone-800 dark:text-stone-200">
                                    {row.host}
                                    {row.is_ip && (
                                        <span className="ml-2 rounded bg-stone-200 px-1.5 py-0.5 text-[10px] font-sans font-medium uppercase tracking-wide text-stone-600 dark:bg-stone-800 dark:text-stone-300">
                                            IP
                                        </span>
                                    )}
                                </td>
                                <td className="py-2 pr-3 text-stone-600 dark:text-stone-400">{row.count}</td>
                                <td className="py-2 text-stone-600 dark:text-stone-400">
                                    {linkHostAlignmentLabel(row)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}
