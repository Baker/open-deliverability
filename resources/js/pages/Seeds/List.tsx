import { Form } from '@inertiajs/react';
import { useRef, type ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import {
    compactPrimaryButtonClass,
    compactSecondaryButtonClass,
    bodyTextClass,
    dialogBodyClass,
    dialogSmClass,
    emptyClass,
    leadClass,
    listClass,
    listRowClass,
    mutedClass,
    pageClass,
    pageHeaderClass,
    pageTitleClass,
    secondaryButtonClass,
    sectionTitleClass,
} from '../../ui';

type PanelAddress = { provider: string; address: string };
type Trigger = { id: number; address: string };

type Props = {
    triggers: Trigger[];
    panel: PanelAddress[];
    can_rotate: boolean;
};

export default function List({ triggers, panel, can_rotate }: Props) {
    return (
        <div className={pageClass}>
            <div className="flex items-start justify-between gap-4">
                <div className={pageHeaderClass}>
                    <h1 className={pageTitleClass}>Seed list</h1>
                    <p className={`max-w-2xl ${leadClass} leading-relaxed`}>
                        Send the test message to every address below. Any of the four trigger addresses starts the
                        placement check when Inbound Parse receives it. The other addresses are the inboxes we read over
                        IMAP.
                    </p>
                </div>
                <a href="/seed-list.csv" className={`shrink-0 ${secondaryButtonClass}`}>
                    Download CSV
                </a>
            </div>
            <section className="flex flex-col gap-4">
                <div className="flex items-start justify-between gap-4">
                    <h2 className={sectionTitleClass}>Trigger addresses</h2>
                    {can_rotate && <RotateAddresses />}
                </div>
                <ul className={listClass}>
                    {triggers.map((trigger) => (
                        <li key={trigger.id} className="py-3">
                            <span className={`font-mono ${bodyTextClass}`}>{trigger.address}</span>
                        </li>
                    ))}
                </ul>
            </section>
            <ul className={listClass}>
                {panel.length === 0 && <li className={emptyClass}>No seed inboxes are connected yet.</li>}
                {panel.map((entry) => (
                    <li key={entry.address} className={listRowClass}>
                        <span className={`font-mono ${bodyTextClass}`}>{entry.address}</span>
                        <span className={mutedClass}>{entry.provider}</span>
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
                className={`shrink-0 ${secondaryButtonClass}`}
            >
                Rotate addresses
            </button>
            <dialog
                ref={dialog}
                className={dialogSmClass}
                onClick={(event) => {
                    if (event.target === dialog.current) {
                        dialog.current?.close();
                    }
                }}
            >
                <h3 className={sectionTitleClass}>Rotate these addresses?</h3>
                <div className={dialogBodyClass}>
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
                                className={compactSecondaryButtonClass}
                            >
                                Cancel
                            </button>
                            <button type="submit" disabled={processing} className={compactPrimaryButtonClass}>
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
