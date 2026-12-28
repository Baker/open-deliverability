import { PencilIcon } from '@heroicons/react/16/solid';
import { Form } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode, type RefObject } from 'react';

import { compactPrimaryButtonClass, compactSecondaryButtonClass, dialogSmClass, iconClass, sectionTitleClass } from '../ui';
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
                    <PencilIcon aria-hidden="true" className={iconClass} />
                </button>
            </Tip>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className={dialogSmClass}
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className={sectionTitleClass}>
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
                                    className={compactSecondaryButtonClass}
                                >
                                    Cancel
                                </button>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className={compactPrimaryButtonClass}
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
