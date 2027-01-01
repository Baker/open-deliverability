import type { ReactNode } from 'react';

export default function Tip({ label, children }: { label: string; children: ReactNode }) {
    return (
        <span className="group relative inline-flex">
            {children}
            <span className="pointer-events-none absolute bottom-full left-1/2 z-20 mb-1.5 -translate-x-1/2 rounded bg-stone-900 px-2 py-1 text-xs whitespace-nowrap text-white opacity-0 shadow-sm transition-opacity group-hover:opacity-100 group-focus-within:opacity-100 dark:bg-stone-100 dark:text-stone-900 dark:shadow-none">
                {label}
            </span>
        </span>
    );
}

export function iconButtonClass(danger = false): string {
    return `inline-flex items-center justify-center rounded-md p-1.5 text-stone-500 ring-1 ring-stone-950/10 hover:bg-stone-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-400 dark:ring-white/10 dark:hover:bg-stone-800 ${danger ? 'hover:text-red-700 dark:hover:text-red-400' : 'hover:text-stone-800 dark:hover:text-stone-100'}`;
}
