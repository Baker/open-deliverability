import { useId, useRef, useState } from 'react';

import { compactSecondaryButtonClass, dialogMdClass, secondaryButtonClass, sectionTitleClass } from '../ui';
import ImportDropzone from './ImportDropzone';

export default function ImportDialog({ action, title }: { action: string; title: string }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleId = useId();
    const [session, setSession] = useState(0);

    return (
        <>
            <button
                type="button"
                onClick={() => {
                    setSession((value) => value + 1);
                    dialog.current?.showModal();
                }}
                className={secondaryButtonClass}
            >
                Import
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className={dialogMdClass}
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className={sectionTitleClass}>
                    {title}
                </h3>
                <div key={session}>
                    <ImportDropzone action={action} compact />
                </div>
                <div className="mt-4 flex justify-end">
                    <button
                        type="button"
                        onClick={() => dialog.current?.close()}
                        className={compactSecondaryButtonClass}
                    >
                        Cancel
                    </button>
                </div>
            </dialog>
        </>
    );
}
