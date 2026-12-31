const tones: Record<string, string> = {
    listed: 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200',
    spam: 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200',
    error: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    clean: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    inbox: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    promotions: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    social: 'bg-sky-100 text-sky-900 dark:bg-sky-950 dark:text-sky-200',
    updates: 'bg-sky-100 text-sky-900 dark:bg-sky-950 dark:text-sky-200',
    pending: 'bg-stone-100 text-stone-600 dark:bg-stone-800 dark:text-stone-300',
    missing: 'bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-200',
    ok: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    none: 'bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-200',
    null_mx: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    forward_confirmed: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    mismatch: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    partial_no_match: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    skipped: 'bg-stone-200 text-stone-700 dark:bg-stone-800 dark:text-stone-200',
    unknown: 'bg-stone-100 text-stone-600 dark:bg-stone-800 dark:text-stone-300',
    open: 'bg-sky-100 text-sky-900 dark:bg-sky-950 dark:text-sky-200',
    complete: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    permerror: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
    warning: 'bg-amber-100 text-amber-900 dark:bg-amber-950 dark:text-amber-200',
};

export function dnsHealthBadgeTone(status: string, permerror?: boolean, warn?: boolean): string {
    if (permerror || status === 'permerror') {
        return 'permerror';
    }
    if (warn) {
        return 'warning';
    }
    if (status === 'error') {
        return 'error';
    }
    return status;
}

export default function Status({ value, label }: { value: string; label?: string }) {
    return (
        <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${tones[value] ?? tones.unknown}`}>
            {label ?? value}
        </span>
    );
}
