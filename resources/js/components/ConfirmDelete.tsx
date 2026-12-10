import { Form } from '@inertiajs/react';
import { useId, useRef, type ReactNode } from 'react';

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
            <button
                type="button"
                onClick={() => dialog.current?.showModal()}
                className="text-sm text-stone-500 hover:text-red-700"
            >
                Remove
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40"
                onClick={(event) => {
                    if (event.target === dialog.current) {
                        dialog.current?.close();
                    }
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    {title}
                </h3>
                <div className="mt-3 space-y-3 text-sm leading-relaxed text-stone-600">{children}</div>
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
                                className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50"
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
