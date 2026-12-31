const placementOrder = ['inbox', 'promotions', 'social', 'updates', 'spam', 'missing', 'pending', 'error'] as const;

export type PlacementSummaryData = {
    total: number;
    provisional: boolean;
    counts: Record<string, number>;
    rates?: Record<string, number>;
};

type Props = {
    summary: PlacementSummaryData;
    title?: string;
};

export function PlacementSummaryPanel({ summary, title }: Props) {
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

    const rows = statusRows(summary);

    return (
        <section className="rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
            <div className="flex flex-wrap items-center justify-between gap-3">
                {title && <h2 className="font-medium">{title}</h2>}
                {summary.provisional && (
                    <span className="rounded-full bg-sky-100 px-2 py-0.5 text-xs font-medium text-sky-900 dark:bg-sky-950 dark:text-sky-200">
                        Provisional — still polling inboxes
                    </span>
                )}
            </div>
            <dl className={`mt-4 grid gap-3 sm:grid-cols-2 ${title ? '' : ''}`}>
                {rows.map((row) => (
                    <div key={row.status} className="flex items-baseline justify-between gap-4 text-sm">
                        <dt className="capitalize text-stone-600 dark:text-stone-400">{row.status}</dt>
                        <dd className="tabular-nums font-medium text-stone-900 dark:text-stone-100">
                            {row.count}
                            {row.rateLabel && (
                                <span className="ml-2 font-normal text-stone-500 dark:text-stone-400">
                                    {row.rateLabel}
                                </span>
                            )}
                        </dd>
                    </div>
                ))}
            </dl>
        </section>
    );
}

export function placementSummaryText(summary: PlacementSummaryData | undefined): string {
    if (!summary || summary.total === 0) {
        return '';
    }
    return statusRows(summary)
        .filter((row) => row.count > 0)
        .map((row) => {
            const base = `${row.count} ${row.status}`;
            return row.rateLabel ? `${base} (${row.rateLabel})` : base;
        })
        .join(', ');
}

function statusRows(summary: PlacementSummaryData) {
    const known = placementOrder.map((status) => formatRow(status, summary));
    const extra = Object.keys(summary.counts)
        .filter((status) => !placementOrder.includes(status as (typeof placementOrder)[number]))
        .sort()
        .map((status) => formatRow(status, summary));
    return [...known, ...extra].filter(
        (row) => row.count > 0 || placementOrder.includes(row.status as (typeof placementOrder)[number]),
    );
}

function formatRow(status: string, summary: PlacementSummaryData) {
    const count = summary.counts[status] ?? 0;
    const rate = summary.rates?.[status];
    const rateLabel = rate === undefined ? '' : formatRate(rate);
    return { status, count, rateLabel };
}

function formatRate(rate: number): string {
    const rounded = Math.round(rate * 10) / 10;
    if (Number.isInteger(rounded)) {
        return `${rounded}%`;
    }
    return `${rounded.toFixed(1)}%`;
}
