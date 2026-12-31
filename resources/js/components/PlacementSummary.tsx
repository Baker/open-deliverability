import { ProvisionalBadge } from './ProvisionalBadge';
import {
    displayBuckets,
    formatShareTenths,
    formatStatusShare,
    gmailTabsCount,
    placementDashboardText,
    providerLabel,
    type PlacementCounts,
} from '../lib/placementDisplay';

export type PlacementSummaryData = {
    total: number;
    provisional: boolean;
    counts: PlacementCounts;
    rates?: Record<string, number>;
};

type PanelProps = {
    summary: PlacementSummaryData;
    title?: string;
};

const tabBreakdownKeys = ['promotions', 'social', 'updates'] as const;
const primaryKeys = new Set(['inbox', 'spam', 'missing']);

const bucketLabels: Record<string, string> = {
    inbox: 'Inbox (primary)',
    gmail_tabs: 'Gmail tabs',
    promotions: 'Promotions',
    social: 'Social',
    updates: 'Updates',
    spam: 'Spam',
    missing: 'Missing',
    pending: 'Pending',
    error: 'Error',
};

export function PlacementSummaryPanel({ summary, title }: PanelProps) {
    if (summary.total === 0) {
        return (
            <section className="rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                {title && <h2 className="font-medium">{title}</h2>}
                <p className={`text-sm text-stone-500 dark:text-stone-400 ${title ? 'mt-2' : ''}`}>
                    No seed inboxes were checked for this test.
                </p>
            </section>
        );
    }

    const pending = summary.counts.pending ?? 0;
    const rows = overallRows(summary);

    return (
        <section className="rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
            <div className="flex flex-col gap-3">
                {title && <h2 className="font-medium">{title}</h2>}
                <p className="text-sm text-stone-600 dark:text-stone-400">
                    {summary.total} seed {summary.total === 1 ? 'inbox' : 'inboxes'} · share of all seeds
                </p>
                {summary.provisional && <ProvisionalBadge pending={pending} total={summary.total} />}
            </div>
            <dl className="mt-4 grid gap-x-6 gap-y-4 sm:grid-cols-2">
                {rows.map((row) => (
                    <div key={row.key} className={`min-w-0 ${row.nested ? 'sm:col-span-2 sm:pl-4' : ''}`}>
                        <div className="flex items-baseline justify-between gap-6 text-sm">
                            <dt
                                className={`min-w-0 ${row.emphasis ? 'font-semibold text-stone-900 dark:text-stone-100' : 'text-stone-600 dark:text-stone-400'}`}
                            >
                                {row.label}
                            </dt>
                            <dd
                                className={`shrink-0 tabular-nums ${row.emphasis ? 'font-semibold text-stone-900 dark:text-stone-100' : 'font-medium text-stone-900 dark:text-stone-100'}`}
                            >
                                {row.count}
                                <span className="ml-2 font-normal text-stone-500 dark:text-stone-400">{row.share}</span>
                            </dd>
                        </div>
                        {row.note && <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">{row.note}</p>}
                    </div>
                ))}
            </dl>
            <RateFootnote />
        </section>
    );
}

export function ProviderPlacementTable({ byProvider }: { byProvider: Record<string, PlacementSummaryData> }) {
    const providers = ['gmail', 'outlook', 'imap'].filter((key) => byProvider[key]?.total > 0);
    const extra = Object.keys(byProvider)
        .filter((key) => !providers.includes(key))
        .sort();
    const ordered = [...providers, ...extra];
    if (ordered.length === 0) {
        return null;
    }

    const columns = [
        { key: 'inbox', label: 'Inbox (primary)' },
        { key: 'gmail_tabs', label: 'Gmail tabs' },
        { key: 'spam', label: 'Spam' },
        { key: 'missing', label: 'Missing' },
        { key: 'pending', label: 'Pending' },
        { key: 'error', label: 'Error' },
    ];

    return (
        <section className="rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
            <h2 className="font-medium">Placement by provider</h2>
            <div className="mt-4 overflow-x-auto">
                <table className="w-full min-w-[36rem] text-left text-sm">
                    <thead>
                        <tr className="border-b border-stone-200 dark:border-stone-700">
                            <th className="pb-2 pr-4 font-medium text-stone-600 dark:text-stone-400">Provider</th>
                            {columns.map((column) => (
                                <th
                                    key={column.key}
                                    className={`pb-2 pr-4 font-medium whitespace-nowrap ${primaryKeys.has(column.key) || column.key === 'gmail_tabs' ? 'text-stone-900 dark:text-stone-100' : 'text-stone-600 dark:text-stone-400'}`}
                                >
                                    {column.label}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {ordered.map((provider) => {
                            const summary = byProvider[provider];
                            const cells = displayBuckets(summary.counts, summary.total);
                            const cellMap = new Map(cells.map((cell) => [cell.key, cell]));
                            return (
                                <tr key={provider} className="border-b border-stone-100 dark:border-stone-800">
                                    <td className="py-2 pr-4 font-medium whitespace-nowrap">
                                        {providerLabel(provider)}
                                    </td>
                                    {columns.map((column) => {
                                        const cell = cellMap.get(column.key);
                                        const count =
                                            column.key === 'gmail_tabs'
                                                ? gmailTabsCount(summary.counts)
                                                : (summary.counts[column.key] ?? 0);
                                        const share = cell
                                            ? formatShareTenths(cell.rateTenths, count)
                                            : formatShareTenths(0, 0);
                                        return (
                                            <td
                                                key={column.key}
                                                className={`py-2 pr-4 tabular-nums whitespace-nowrap ${primaryKeys.has(column.key) ? 'font-semibold' : ''}`}
                                            >
                                                {count > 0 ? (
                                                    <>
                                                        {count}{' '}
                                                        <span className="text-stone-500 dark:text-stone-400">
                                                            ({share})
                                                        </span>
                                                    </>
                                                ) : (
                                                    <span className="text-stone-400 dark:text-stone-500">—</span>
                                                )}
                                            </td>
                                        );
                                    })}
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
            <p className="mt-3 text-xs text-stone-500 dark:text-stone-400">
                Gmail tabs combines promotions, social, and updates. Shares use largest-remainder rounding and sum to
                100% per row.
            </p>
        </section>
    );
}

export function placementSummaryText(summary: PlacementSummaryData | undefined): string {
    if (!summary || summary.total === 0) {
        return '';
    }
    return placementDashboardText(summary.counts, summary.total);
}

export function placementEmptyMessage(summary: PlacementSummaryData | undefined): string {
    if (summary && summary.total === 0) {
        return 'No seed inboxes were checked for this test.';
    }
    return '';
}

type OverallRow = {
    key: string;
    label: string;
    count: number;
    share: string;
    emphasis: boolean;
    nested?: boolean;
    note?: string;
};

function overallRows(summary: PlacementSummaryData): OverallRow[] {
    const { counts, total } = summary;
    const dashboardRates = displayBuckets(counts, total);
    const shareFor = (key: string, count: number) => {
        if (key === 'gmail_tabs') {
            const row = dashboardRates.find((item) => item.key === key);
            return formatShareTenths(row?.rateTenths ?? 0, count);
        }
        return formatStatusShare(counts, total, key);
    };

    const rows: OverallRow[] = [];
    const push = (key: string, label: string, count: number, emphasis: boolean, note?: string, nested = false) => {
        if (count <= 0 && !['inbox', 'spam', 'missing', 'pending', 'error', 'gmail_tabs'].includes(key)) {
            return;
        }
        if (count <= 0 && key !== 'inbox' && key !== 'spam' && key !== 'missing') {
            return;
        }
        rows.push({
            key,
            label,
            count,
            share: count > 0 ? shareFor(key, count) : '0%',
            emphasis,
            nested,
            note,
        });
    };

    push('inbox', bucketLabels.inbox, counts.inbox ?? 0, true);
    const tabs = gmailTabsCount(counts);
    push('gmail_tabs', bucketLabels.gmail_tabs, tabs, false);
    for (const tab of tabBreakdownKeys) {
        const count = counts[tab] ?? 0;
        if (count > 0) {
            rows.push({
                key: tab,
                label: bucketLabels[tab],
                count,
                share: shareFor(tab, count),
                emphasis: false,
                nested: true,
            });
        }
    }
    push('spam', bucketLabels.spam, counts.spam ?? 0, true);
    push(
        'missing',
        bucketLabels.missing,
        counts.missing ?? 0,
        true,
        counts.missing ? 'Missing: not found by the deadline. Retest and check for bounces.' : undefined,
    );
    if ((counts.pending ?? 0) > 0) {
        push('pending', bucketLabels.pending, counts.pending ?? 0, false);
    }
    push(
        'error',
        bucketLabels.error,
        counts.error ?? 0,
        true,
        counts.error ? "Error: we couldn't check this seed inbox." : undefined,
    );

    return rows;
}

function RateFootnote() {
    return (
        <p className="mt-4 text-xs text-stone-500 dark:text-stone-400">
            Percentages use largest-remainder rounding across inbox, Gmail tabs, spam, missing, pending, and error.
        </p>
    );
}
