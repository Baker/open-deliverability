import { Form } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode, type RefObject } from 'react';

import Tip, { iconButtonClass } from './Tip';

export default function EditorDialog({
    title,
    action,
    children,
}: {
    title: string;
    action: string;
    children: (form: { errors: Record<string, string>; processing: boolean }) => ReactNode;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleId = useId();
    const [session, setSession] = useState(0);

    return (
        <>
            <Tip label="Edit">
                <button
                    type="button"
                    aria-label="Edit"
                    onClick={() => {
                        setSession((value) => value + 1);
                        dialog.current?.showModal();
                    }}
                    className={iconButtonClass()}
                >
                    <Cog />
                </button>
            </Tip>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    {title}
                </h3>
                <Form
                    key={session}
                    action={action}
                    method="post"
                    options={{ preserveScroll: true }}
                    onSuccess={() => dialog.current?.close()}
                    className="mt-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <ReopenOnError errors={errors} dialog={dialog} />
                            {children({ errors, processing })}
                            <div className="mt-6 flex justify-end gap-3">
                                <button
                                    type="button"
                                    onClick={() => dialog.current?.close()}
                                    className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                >
                                    Cancel
                                </button>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                                >
                                    Save
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </dialog>
        </>
    );
}

function ReopenOnError({
    errors,
    dialog,
}: {
    errors: Record<string, string>;
    dialog: RefObject<HTMLDialogElement | null>;
}) {
    const message = Object.values(errors).filter(Boolean).join('\n');
    useEffect(() => {
        if (!message || !dialog.current || dialog.current.open) return;
        dialog.current.showModal();
    }, [message, dialog]);
    return null;
}

function Cog() {
    return (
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
                d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.325.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 0 1 1.37.49l1.296 2.247a1.125 1.125 0 0 1-.26 1.431l-1.003.827c-.293.241-.438.613-.43.992a7.723 7.723 0 0 1 0 .255c-.008.378.137.75.43.991l1.004.827c.424.35.534.955.26 1.43l-1.298 2.247a1.125 1.125 0 0 1-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.47 6.47 0 0 1-.22.128c-.331.183-.581.495-.644.869l-.213 1.281c-.09.543-.56.94-1.11.94h-2.594c-.55 0-1.019-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 0 1-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 0 1-1.369-.49l-1.297-2.247a1.125 1.125 0 0 1 .26-1.431l1.004-.827c.292-.24.437-.613.43-.991a6.932 6.932 0 0 1 0-.255c.007-.38-.138-.751-.43-.992l-1.004-.827a1.125 1.125 0 0 1-.26-1.43l1.297-2.247a1.125 1.125 0 0 1 1.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.086.22-.128.332-.183.582-.495.644-.869l.214-1.28Z"
            />
            <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
        </svg>
    );
}
