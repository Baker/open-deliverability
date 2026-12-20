import { useId, useRef, useState } from 'react';

import { ImportDropzone } from '../pages/Monitors/ImportUpload';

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
                className="rounded-md border border-stone-300 px-4 py-2 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
            >
                Import
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(32rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    {title}
                </h3>
                <div key={session}>
                    <ImportDropzone action={action} />
                </div>
                <div className="mt-4 flex justify-end">
                    <button
                        type="button"
                        onClick={() => dialog.current?.close()}
                        className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                    >
                        Cancel
                    </button>
                </div>
            </dialog>
        </>
    );
}
