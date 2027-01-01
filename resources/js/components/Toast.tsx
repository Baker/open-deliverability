import { XMarkIcon } from '@heroicons/react/16/solid';
import { useEffect, useState } from 'react';

import { iconClass } from '../ui';

export const toastMs = 6000;

export default function Toast({ message }: { message: string }) {
    const [visible, setVisible] = useState(true);

    useEffect(() => {
        setVisible(true);
        const id = window.setTimeout(() => setVisible(false), toastMs);
        return () => window.clearTimeout(id);
    }, [message]);

    if (!visible) return null;

    return (
        <div className="pointer-events-none fixed inset-x-4 bottom-4 z-50 flex justify-center sm:inset-x-auto sm:right-4 sm:justify-end">
            <div
                role="status"
                className="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-lg bg-white px-4 py-3 text-base text-stone-900 shadow-lg ring-1 ring-stone-950/10 sm:text-sm dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:ring-white/10"
            >
                <p className="min-w-0 flex-1 text-pretty">{message}</p>
                <button
                    type="button"
                    aria-label="Dismiss"
                    onClick={() => setVisible(false)}
                    className="relative -mr-1 inline-flex size-6 shrink-0 items-center justify-center rounded-md text-stone-500 hover:bg-stone-100 hover:text-stone-800 dark:text-stone-400 dark:hover:bg-stone-800 dark:hover:text-stone-100"
                >
                    <span
                        className="absolute top-1/2 left-1/2 size-[max(100%,3rem)] -translate-1/2 pointer-fine:hidden"
                        aria-hidden="true"
                    />
                    <XMarkIcon aria-hidden="true" className={iconClass} />
                </button>
            </div>
        </div>
    );
}

export function notice(flash: unknown, status: unknown): string | null {
    if (
        flash &&
        typeof flash === 'object' &&
        'toast' in flash &&
        typeof flash.toast === 'string' &&
        flash.toast !== ''
    ) {
        return flash.toast;
    }
    if (typeof status === 'string' && status !== '') return status;
    return null;
}
