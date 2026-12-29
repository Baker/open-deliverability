import { Form } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import SelectChevron, { selectWrapClass } from '../../components/SelectChevron';
import {
    emptyClass,
    errorClass,
    fieldClass,
    labelClass,
    labelTextClass,
    leadClass,
    listClass,
    mutedClass,
    pageClass,
    pageHeaderClass,
    pageTitleClass,
    primaryButtonClass,
    selectClass,
} from '../../ui';

type Inbox = {
    id: number;
    provider: string;
    address: string;
    host: string;
    port: number;
    encryption: string;
    username: string;
    active: boolean;
};

const presets: Record<string, { host: string; port: number }> = {
    gmail: { host: 'imap.gmail.com', port: 993 },
    outlook: { host: 'outlook.office365.com', port: 993 },
    imap: { host: '', port: 993 },
};

export default function SeedInboxes({ inboxes }: { inboxes: Inbox[] }) {
    const [provider, setProvider] = useState('gmail');
    const preset = presets[provider];

    return (
        <div className={pageClass}>
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Seed inboxes</h1>
                <p className={leadClass}>These mailboxes are shared. Customers see the addresses, not the passwords.</p>
            </div>

            <Form action="/admin/seed-inboxes" method="post" className="grid gap-4 sm:grid-cols-2">
                {({ errors, processing }) => (
                    <>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Provider</span>
                            <span className={`mt-1 ${selectWrapClass}`}>
                                <select
                                    name="provider"
                                    value={provider}
                                    onChange={(event) => setProvider(event.target.value)}
                                    className={`${selectClass} col-span-full row-start-1 mt-0`}
                                >
                                    <option value="gmail">Gmail</option>
                                    <option value="outlook">Outlook</option>
                                    <option value="imap">IMAP</option>
                                </select>
                                <SelectChevron />
                            </span>
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Address</span>
                            <input name="address" type="email" className={`mt-1 ${fieldClass}`} />
                            {errors.address && <span className={errorClass}>{errors.address}</span>}
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Host</span>
                            <input
                                name="host"
                                defaultValue={preset.host}
                                key={provider}
                                className={`mt-1 ${fieldClass}`}
                            />
                            {errors.host && <span className={errorClass}>{errors.host}</span>}
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Port</span>
                            <input
                                name="port"
                                type="number"
                                defaultValue={preset.port}
                                key={`${provider}-port`}
                                className={`mt-1 ${fieldClass}`}
                            />
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Encryption</span>
                            <span className={`mt-1 ${selectWrapClass}`}>
                                <select
                                    name="encryption"
                                    defaultValue="tls"
                                    className={`${selectClass} col-span-full row-start-1 mt-0`}
                                >
                                    <option value="tls">TLS</option>
                                    <option value="starttls">STARTTLS</option>
                                    <option value="none">None</option>
                                </select>
                                <SelectChevron />
                            </span>
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Username</span>
                            <input name="username" className={`mt-1 ${fieldClass}`} />
                            {errors.username && <span className={errorClass}>{errors.username}</span>}
                        </label>
                        <label className={`${labelClass} sm:col-span-2`}>
                            <span className={labelTextClass}>Password</span>
                            <input name="password" type="password" className={`mt-1 ${fieldClass}`} />
                            {errors.password && <span className={errorClass}>{errors.password}</span>}
                        </label>
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Add inbox
                        </button>
                    </>
                )}
            </Form>

            <ul className={listClass}>
                {inboxes.length === 0 && <li className={emptyClass}>No seed inboxes yet.</li>}
                {inboxes.map((inbox) => (
                    <li key={inbox.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                        <div className="flex flex-col gap-1">
                            <p className="font-medium">
                                {inbox.address}{' '}
                                <span className="font-normal text-stone-500 dark:text-stone-400">
                                    ({inbox.provider})
                                </span>
                            </p>
                            <p className={mutedClass}>
                                {inbox.username} @ {inbox.host}:{inbox.port} · {inbox.encryption}
                            </p>
                        </div>
                        <div className="flex items-center gap-3">
                            <Form action={`/admin/seed-inboxes/${inbox.id}/tests`} method="post">
                                {({ errors }) => (
                                    <>
                                        <button
                                            type="submit"
                                            className="text-base text-stone-700 hover:underline sm:text-sm dark:text-stone-300"
                                        >
                                            Test connection
                                        </button>
                                        {errors.connection && (
                                            <span className="ml-2 text-base text-red-700 sm:text-sm dark:text-red-300">
                                                {errors.connection}
                                            </span>
                                        )}
                                    </>
                                )}
                            </Form>
                            <ConfirmDelete
                                action={`/admin/seed-inboxes/${inbox.id}`}
                                title={`Remove ${inbox.address}?`}
                            >
                                <p>Customers stop seeing this address on the seed list.</p>
                                <p>
                                    Placement results already stored for this inbox stay on past tests. A test still
                                    checking it can finish that mailbox.
                                </p>
                            </ConfirmDelete>
                        </div>
                    </li>
                ))}
            </ul>
        </div>
    );
}

SeedInboxes.layout = (page: ReactNode) => pageLayout(page);
