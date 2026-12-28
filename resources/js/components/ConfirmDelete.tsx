import { TrashIcon } from '@heroicons/react/16/solid';
import { Form } from '@inertiajs/react';
import { useEffect, useId, useRef, type ReactNode, type RefObject } from 'react';

import {
    bodyTextClass,
    compactSecondaryButtonClass,
    dangerButtonClass,
    dialogBodyClass,
    dialogSmClass,
    iconClass,
    secondaryButtonClass,
    sectionTitleClass,
} from '../ui';
import Tip, { iconButtonClass } from './Tip';

export default function ConfirmDelete({
    action,
    title,
    label = 'Remove',
    confirm = 'Remove',
    appearance = 'icon',
    method = 'delete',
    children,
}: {
    action: string;
    title: string;
    label?: string;
    confirm?: string;
    appearance?: 'icon' | 'text' | 'button';
    method?: 'delete' | 'post';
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

    const trigger = (
        <button
            type="button"
            aria-label={label}
            onClick={() => dialog.current?.showModal()}
            className={
                appearance === 'text'
                    ? 'rounded-md px-3 py-1.5 text-sm text-red-700 hover:bg-red-50 dark:text-red-300 dark:hover:bg-red-950'
                    : appearance === 'button'
                      ? secondaryButtonClass
                      : iconButtonClass(true)
            }
        >
            {appearance === 'icon' ? (
                <TrashIcon aria-hidden="true" className={iconClass} />
            ) : appearance === 'text' ? (
                confirm
            ) : (
                label
            )}
        </button>
    );

    return (
        <div className="inline-flex flex-col items-end">
            {appearance === 'icon' ? <Tip label={label}>{trigger}</Tip> : trigger}
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className={dialogSmClass}
                onClick={(event) => {
                    if (event.target === dialog.current) {
                        dialog.current?.close();
                    }
                }}
            >
                <h3 id={titleId} className={sectionTitleClass}>
                    {title}
                </h3>
                <div className={dialogBodyClass}>
                    {children}
                </div>
                <Form id={formId} action={action} method={method} options={{ preserveScroll: true }} className="mt-6">
                    {({ errors, processing }) => {
                        const message = firstError(errors);
                        return (
                            <>
                                <DialogError message={message} dialog={dialog} />
                                <div className="flex justify-end gap-3">
                                    <button
                                        type="button"
                                        onClick={() => dialog.current?.close()}
                                        className={compactSecondaryButtonClass}
                                    >
                                        Cancel
                                    </button>
                                    <button
                                        type="button"
                                        onClick={confirmAndClose}
                                        disabled={processing}
                                        className={dangerButtonClass}
                                    >
                                        {confirm}
                                    </button>
                                </div>
                            </>
                        );
                    }}
                </Form>
            </dialog>
        </div>
    );
}

function DialogError({
    message,
    dialog,
}: {
    message: string | undefined;
    dialog: RefObject<HTMLDialogElement | null>;
}) {
    useEffect(() => {
        if (message) dialog.current?.showModal();
    }, [dialog, message]);

    if (!message) return null;
    return <p className={`mb-4 ${bodyTextClass} text-red-700 dark:text-red-300`}>{message}</p>;
}

function firstError(errors: Record<string, string>) {
    return Object.values(errors).find((value) => value !== '');
}
