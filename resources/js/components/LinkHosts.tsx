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

type Props = { linkHosts: SeedLinkHostsData; fromAddress?: string };

function fromDomainLabel(fromAddress?: string): string {
    if (!fromAddress) {
        return 'From';
    }
    const at = fromAddress.lastIndexOf('@');
    return at >= 0 ? fromAddress.slice(at + 1).trim() : fromAddress.trim();
}

function linkHostsSummary(linkHosts: Extract<SeedLinkHostsData, { recorded: true }>, fromDomain: string): string {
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
    const parts: string[] = [];
    if (sameOrg > 0) {
        parts.push(`${sameOrg} same organization as From ${fromDomain}`);
    }
    if (thirdParty > 0) {
        parts.push(`${thirdParty} third-party`);
    }
    return `${total} ${noun}: ${parts.join(', ')}.`;
}

export function LinkHostsPanel({ linkHosts, fromAddress }: Props) {
    if (!linkHosts.recorded) {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link hosts</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Link hosts were not recorded for this test.
                </p>
            </section>
        );
    }

    if (linkHosts.hosts.length === 0) {
        return (
            <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
                <h3 className="text-sm font-medium">Link hosts</h3>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">No links found</p>
            </section>
        );
    }

    const fromDomain = fromDomainLabel(fromAddress);
    const summary = linkHostsSummary(linkHosts, fromDomain);

    return (
        <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">Link hosts</h3>
            <p className="mt-2 text-sm font-medium text-stone-800 dark:text-stone-200">{summary}</p>
            <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">
                Hosts extracted from plain text and HTML links in the message received at the seed MX. The host shown is
                the one in each link (click-tracking hosts such as u12345.ct.sendgrid.net appear here, not the final
                landing domain). Alignment with From is informational only.
            </p>
            {linkHosts.omitted > 0 && (
                <p className="mt-2 text-xs text-amber-700 dark:text-amber-400">
                    Showing the first {linkHosts.hosts.length} unique hosts; {linkHosts.omitted} more were not listed.
                </p>
            )}
            <table className="mt-4 w-full text-left text-sm">
                <thead className="text-xs uppercase tracking-wide text-stone-500 dark:text-stone-400">
                    <tr>
                        <th className="pb-2 font-medium">Host</th>
                        <th className="pb-2 font-medium">Links</th>
                        <th className="pb-2 font-medium">Alignment with From</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-stone-200 dark:divide-stone-700">
                    {linkHosts.hosts.map((row) => (
                        <tr key={row.host}>
                            <td className="py-2 font-mono text-stone-800 dark:text-stone-200">
                                {row.host}
                                {row.is_ip && (
                                    <span className="ml-2 rounded bg-stone-200 px-1.5 py-0.5 text-[10px] font-sans font-medium uppercase tracking-wide text-stone-600 dark:bg-stone-800 dark:text-stone-300">
                                        IP
                                    </span>
                                )}
                            </td>
                            <td className="py-2 text-stone-600 dark:text-stone-400">{row.count}</td>
                            <td className="py-2 text-stone-600 dark:text-stone-400">
                                {row.is_ip
                                    ? 'Third-party'
                                    : row.same_org_as_from
                                      ? 'Same organizational domain as From'
                                      : 'Third-party'}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </section>
    );
}
