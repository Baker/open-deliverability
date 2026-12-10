const tones: Record<string, string> = {
    listed: 'bg-red-100 text-red-800',
    spam: 'bg-red-100 text-red-800',
    error: 'bg-amber-100 text-amber-900',
    clean: 'bg-emerald-100 text-emerald-800',
    inbox: 'bg-emerald-100 text-emerald-800',
    promotions: 'bg-amber-100 text-amber-900',
    social: 'bg-sky-100 text-sky-900',
    updates: 'bg-sky-100 text-sky-900',
    pending: 'bg-stone-100 text-stone-600',
    missing: 'bg-stone-200 text-stone-700',
    unknown: 'bg-stone-100 text-stone-600',
    open: 'bg-sky-100 text-sky-900',
    complete: 'bg-emerald-100 text-emerald-800',
};

export default function Status({ value }: { value: string }) {
    return (
        <span className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${tones[value] ?? tones.unknown}`}>
            {value}
        </span>
    );
}
