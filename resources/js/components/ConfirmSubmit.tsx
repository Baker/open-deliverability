import { Form } from '@inertiajs/react';
import { useId, useRef, type ReactNode } from 'react';

import Tip, { iconButtonClass } from './Tip';

export default function ConfirmSubmit({
    action,
    title,
    label,
    confirm,
    danger,
    icon,
    fields,
    children,
}: {
    action: string;
    title: string;
    label: string;
    confirm: string;
    danger?: boolean;
    icon: ReactNode;
    fields: Record<string, string>;
    children: ReactNode;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const formId = useId();
    const titleId = useId();

    function confirmAndClose() {
        const top = window.scrollY;
        dialog.current?.close();
        window.scrollTo(0, top);
        const form = document.getElementById(formId);
        if (form instanceof HTMLFormElement) {
            form.requestSubmit();
        }
    }

    return (
        <>
            <Tip label={label}>
                <button
                    type="button"
                    aria-label={label}
                    onClick={() => dialog.current?.showModal()}
                    className={iconButtonClass(danger)}
                >
                    {icon}
                </button>
            </Tip>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60"
                onClick={(event) => {
                    if (event.target === dialog.current) {
                        dialog.current?.close();
                    }
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    {title}
                </h3>
                <div className="mt-3 space-y-3 text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                    {children}
                </div>
                <Form
                    id={formId}
                    action={action}
                    method="post"
                    options={{ preserveScroll: true }}
                    className="mt-6 flex justify-end gap-3"
                >
                    {({ processing }) => (
                        <>
                            {Object.entries(fields).map(([name, value]) => (
                                <input key={name} type="hidden" name={name} value={value} />
                            ))}
                            <button
                                type="button"
                                onClick={() => dialog.current?.close()}
                                className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                            >
                                Cancel
                            </button>
                            <button
                                type="button"
                                onClick={confirmAndClose}
                                disabled={processing}
                                className={
                                    danger
                                        ? 'rounded-md bg-red-700 px-3 py-1.5 text-sm text-white hover:bg-red-800 disabled:opacity-60'
                                        : 'rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300'
                                }
                            >
                                {confirm}
                            </button>
                        </>
                    )}
                </Form>
            </dialog>
        </>
    );
}
