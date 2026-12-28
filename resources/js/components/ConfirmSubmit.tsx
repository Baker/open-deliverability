import { Form } from '@inertiajs/react';
import { useId, useRef, type ReactNode } from 'react';

import {
    compactPrimaryButtonClass,
    compactSecondaryButtonClass,
    dangerButtonClass,
    dialogBodyClass,
    dialogSmClass,
    sectionTitleClass,
} from '../ui';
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
                                className={compactSecondaryButtonClass}
                            >
                                Cancel
                            </button>
                            <button
                                type="button"
                                onClick={confirmAndClose}
                                disabled={processing}
                                className={danger ? dangerButtonClass : compactPrimaryButtonClass}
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
