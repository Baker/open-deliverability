type Props = {
    pending: number;
    total: number;
    /** Short label on the dashboard; full explanation on the test page. */
    compact?: boolean;
};

export function ProvisionalBadge({ pending, total, compact = false }: Props) {
    const explanation = `Provisional: ${pending} of ${total} seed ${total === 1 ? 'inbox' : 'inboxes'} still pending. Results may change; refresh to update.`;

    if (compact) {
        const pendingNote = `${pending} of ${total} pending`;
        return (
            <span className="inline-flex flex-col items-start gap-1 self-start sm:inline-flex sm:flex-row sm:items-center sm:gap-2 sm:self-auto">
                <span
                    title={explanation}
                    className="rounded-full bg-violet-100 px-2 py-0.5 text-xs font-medium text-violet-950 dark:bg-violet-950 dark:text-violet-100"
                >
                    Provisional
                </span>
                <span className="text-xs text-violet-900/90 dark:text-violet-200/90">{pendingNote}</span>
            </span>
        );
    }

    return (
        <div className="rounded-md border border-violet-200 bg-violet-50 px-3 py-2 text-sm text-violet-950 dark:border-violet-900 dark:bg-violet-950/40 dark:text-violet-100">
            <p className="font-medium">Provisional</p>
            <p className="mt-1 text-violet-900/90 dark:text-violet-200/90">{explanation}</p>
        </div>
    );
}
