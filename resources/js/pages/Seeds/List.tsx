import { Form } from '@inertiajs/react';
import { useRef, type ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

type PanelAddress = { provider: string; address: string };
type Trigger = { id: number; address: string };

type Props = {
    triggers: Trigger[];
    panel: PanelAddress[];
    can_rotate: boolean;
};

export default function List({ triggers, panel, can_rotate }: Props) {
    return (
        <div>
            <div className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="font-serif text-3xl">Seed list</h1>
                    <p className="mt-2 max-w-2xl text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                        Send the test message to every address below. Any of the four trigger addresses starts the
                        placement check when Inbound Parse receives it. The other addresses are the inboxes we read over
                        IMAP.
                    </p>
                </div>
                <a
                    href="/seed-list.csv"
                    className="shrink-0 rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                >
                    Download CSV
                </a>
            </div>
            <section className="mt-8 rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                <div className="flex items-start justify-between gap-4">
                    <h2 className="text-sm font-medium text-stone-500 dark:text-stone-400">Trigger addresses</h2>
                    {can_rotate && <RotateAddresses />}
                </div>
                <ul className="mt-4 divide-y divide-stone-200 dark:divide-stone-800">
                    {triggers.map((trigger) => (
                        <li key={trigger.id} className="py-3">
                            <span className="font-mono text-sm">{trigger.address}</span>
                        </li>
                    ))}
                </ul>
            </section>
            <ul className="mt-6 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                {panel.length === 0 && (
                    <li className="px-4 py-6 text-sm text-stone-500 dark:text-stone-400">
                        No seed inboxes are connected yet.
                    </li>
                )}
                {panel.map((entry) => (
                    <li key={entry.address} className="flex items-center justify-between px-4 py-3">
                        <span className="font-mono text-sm">{entry.address}</span>
                        <span className="text-sm text-stone-500 dark:text-stone-400">{entry.provider}</span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

function RotateAddresses() {
    const dialog = useRef<HTMLDialogElement>(null);

    return (
        <>
            <button
                type="button"
                onClick={() => dialog.current?.showModal()}
                className="shrink-0 rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
            >
                Rotate addresses
            </button>
            <dialog
                ref={dialog}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:backdrop:bg-black/60 dark:inset-ring dark:inset-ring-white/5"
                onClick={(event) => {
                    if (event.target === dialog.current) {
                        dialog.current?.close();
                    }
                }}
            >
                <h3 className="font-serif text-2xl">Rotate these addresses?</h3>
                <div className="mt-3 space-y-3 text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                    <p>
                        This retires every trigger address and replaces it. Mail sent to an old address no longer starts
                        a test.
                    </p>
                    <p>
                        A message already on its way is ignored if Inbound Parse has not received it yet, so that test
                        never opens. A test that has already started keeps checking the panel inboxes.
                    </p>
                </div>
                <Form action="/seed-address-rotations" method="post" className="mt-6 flex justify-end gap-3">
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
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Rotate addresses
                            </button>
                        </>
                    )}
                </Form>
            </dialog>
        </>
    );
}

List.layout = (page: ReactNode) => pageLayout(page);
