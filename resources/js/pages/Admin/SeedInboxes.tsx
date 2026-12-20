import { Form } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';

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
        <div>
            <h1 className="font-serif text-3xl">Seed inboxes</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                These mailboxes are shared. Customers see the addresses, not the passwords.
            </p>

            <Form
                action="/admin/seed-inboxes"
                method="post"
                className="mt-8 grid gap-4 rounded-lg border border-stone-200 bg-white p-5 sm:grid-cols-2 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5"
            >
                {({ errors, processing }) => (
                    <>
                        <label className="text-sm">
                            Provider
                            <select
                                name="provider"
                                value={provider}
                                onChange={(event) => setProvider(event.target.value)}
                                className="mt-1 block w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                            >
                                <option value="gmail">Gmail</option>
                                <option value="outlook">Outlook</option>
                                <option value="imap">IMAP</option>
                            </select>
                        </label>
                        <label className="text-sm">
                            Address
                            <input
                                name="address"
                                type="email"
                                className="mt-1 block w-full rounded-md border border-stone-300 px-3 py-2 dark:border-stone-700"
                            />
                            {errors.address && (
                                <span className="mt-1 block text-red-700 dark:text-red-300">{errors.address}</span>
                            )}
                        </label>
                        <label className="text-sm">
                            Host
                            <input
                                name="host"
                                defaultValue={preset.host}
                                key={provider}
                                className="mt-1 block w-full rounded-md border border-stone-300 px-3 py-2 dark:border-stone-700"
                            />
                            {errors.host && (
                                <span className="mt-1 block text-red-700 dark:text-red-300">{errors.host}</span>
                            )}
                        </label>
                        <label className="text-sm">
                            Port
                            <input
                                name="port"
                                type="number"
                                defaultValue={preset.port}
                                key={`${provider}-port`}
                                className="mt-1 block w-full rounded-md border border-stone-300 px-3 py-2 dark:border-stone-700"
                            />
                        </label>
                        <label className="text-sm">
                            Encryption
                            <select
                                name="encryption"
                                defaultValue="tls"
                                className="mt-1 block w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                            >
                                <option value="tls">TLS</option>
                                <option value="starttls">STARTTLS</option>
                                <option value="none">None</option>
                            </select>
                        </label>
                        <label className="text-sm">
                            Username
                            <input
                                name="username"
                                className="mt-1 block w-full rounded-md border border-stone-300 px-3 py-2 dark:border-stone-700"
                            />
                            {errors.username && (
                                <span className="mt-1 block text-red-700 dark:text-red-300">{errors.username}</span>
                            )}
                        </label>
                        <label className="text-sm sm:col-span-2">
                            Password
                            <input
                                name="password"
                                type="password"
                                className="mt-1 block w-full rounded-md border border-stone-300 px-3 py-2 dark:border-stone-700"
                            />
                            {errors.password && (
                                <span className="mt-1 block text-red-700 dark:text-red-300">{errors.password}</span>
                            )}
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="w-fit rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
                            Add inbox
                        </button>
                    </>
                )}
            </Form>

            <ul className="mt-8 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                {inboxes.length === 0 && (
                    <li className="px-4 py-6 text-sm text-stone-500 dark:text-stone-400">No seed inboxes yet.</li>
                )}
                {inboxes.map((inbox) => (
                    <li key={inbox.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
                        <div>
                            <p className="font-medium">
                                {inbox.address}{' '}
                                <span className="font-normal text-stone-500 dark:text-stone-400">
                                    ({inbox.provider})
                                </span>
                            </p>
                            <p className="text-sm text-stone-500 dark:text-stone-400">
                                {inbox.username} @ {inbox.host}:{inbox.port} · {inbox.encryption}
                            </p>
                        </div>
                        <div className="flex items-center gap-3">
                            <Form action={`/admin/seed-inboxes/${inbox.id}/tests`} method="post">
                                {({ errors }) => (
                                    <>
                                        <button
                                            type="submit"
                                            className="text-sm text-stone-700 hover:underline dark:text-stone-300"
                                        >
                                            Test connection
                                        </button>
                                        {errors.connection && (
                                            <span className="ml-2 text-sm text-red-700 dark:text-red-300">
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
