import { Form } from '@inertiajs/react';
import { useId, useRef, type ReactNode } from 'react';

import Tip, { iconButtonClass } from './Tip';

export default function ConfirmDelete({
    action,
    title,
    children,
}: {
    action: string;
    title: string;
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
            <Tip label="Remove">
                <button
                    type="button"
                    aria-label="Remove"
                    onClick={() => dialog.current?.showModal()}
                    className={iconButtonClass(true)}
                >
                    <svg
                        viewBox="0 0 24 24"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        aria-hidden="true"
                        className="size-5"
                    >
                        <path
                            strokeLinecap="round"
                            strokeLinejoin="round"
                            d="m14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0"
                        />
                    </svg>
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
                    method="delete"
                    options={{ preserveScroll: true }}
                    className="mt-6 flex justify-end gap-3"
                >
                    {({ processing }) => (
                        <>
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
                                className="rounded-md bg-red-700 px-3 py-1.5 text-sm text-white hover:bg-red-800 disabled:opacity-60"
                            >
                                Remove
                            </button>
                        </>
                    )}
                </Form>
            </dialog>
        </>
    );
}
