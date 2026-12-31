export type SeedUnsubscribeCheckData = {
    status: 'pass' | 'warning' | 'not_recorded' | 'unknown';
    label: string;
    warning_code?: string;
    message?: string;
    next_step?: string;
};

type Props = { check: SeedUnsubscribeCheckData };

export function UnsubscribeCheckPanel({ check }: Props) {
    return (
        <section
            className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40"
            aria-labelledby="unsubscribe-check-heading"
        >
            <h3 id="unsubscribe-check-heading" className="text-sm font-medium">
                List-Unsubscribe
            </h3>

            {check.status === 'not_recorded' && (
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-300">{check.label}</p>
            )}

            {check.status === 'pass' && (
                <div className="mt-3 rounded-md border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-950 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-100">
                    <p className="font-medium">{check.label}</p>
                    <p className="mt-1 text-emerald-900/90 dark:text-emerald-200/90">
                        HTTPS List-Unsubscribe URL, List-Unsubscribe-Post one-click header, and a passing DKIM signature
                        covering both headers.
                    </p>
                </div>
            )}

            {check.status === 'unknown' && (
                <div className="mt-3 rounded-md border border-stone-200 bg-white px-3 py-2 text-sm text-stone-800 dark:border-stone-700 dark:bg-stone-900 dark:text-stone-200">
                    <p className="font-medium">{check.label}</p>
                    {check.message && <p className="mt-1 text-stone-600 dark:text-stone-300">{check.message}</p>}
                </div>
            )}

            {check.status === 'warning' && (
                <div className="mt-3 rounded-md border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-950 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-100">
                    <p className="font-medium">{check.label}</p>
                    {check.message && <p className="mt-1 text-amber-900/90 dark:text-amber-200/90">{check.message}</p>}
                    {check.next_step && (
                        <p className="mt-2 text-amber-900/90 dark:text-amber-200/90">{check.next_step}</p>
                    )}
                </div>
            )}
        </section>
    );
}
