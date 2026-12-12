import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';

type IP = { id: number; label: string; address: string; last_status: string };
type Domain = { id: number; label: string; domain: string; last_status: string };

type Props = { ips: IP[]; domains: Domain[] };

export default function Index({ ips, domains }: Props) {
    return (
        <div className="space-y-12">
            <div>
                <h1 className="font-serif text-3xl">Monitors</h1>
                <p className="mt-2 text-sm text-stone-600">
                    IPs and domains checked against the public blocklist catalog.
                </p>
            </div>

            <section>
                <h2 className="font-serif text-2xl">IP addresses</h2>
                <AddMonitor
                    action="/monitored-ips"
                    submit="Add IP"
                    fields={[
                        { label: 'Label', name: 'label' },
                        { label: 'Address', name: 'address' },
                    ]}
                />
                <MonitorList
                    rows={ips.map((ip) => ({
                        id: ip.id,
                        href: `/monitored-ips/${ip.id}`,
                        title: ip.address,
                        label: ip.label,
                        status: ip.last_status,
                        remove: `/monitored-ips/${ip.id}`,
                        kind: 'address' as const,
                    }))}
                    empty="No IP addresses yet."
                />
            </section>

            <section>
                <h2 className="font-serif text-2xl">Domains</h2>
                <AddMonitor
                    action="/monitored-domains"
                    submit="Add domain"
                    fields={[
                        { label: 'Label', name: 'label' },
                        { label: 'Domain', name: 'domain' },
                    ]}
                />
                <MonitorList
                    rows={domains.map((domain) => ({
                        id: domain.id,
                        href: `/monitored-domains/${domain.id}`,
                        title: domain.domain,
                        label: domain.label,
                        status: domain.last_status,
                        remove: `/monitored-domains/${domain.id}`,
                        kind: 'domain' as const,
                    }))}
                    empty="No domains yet."
                />
            </section>
        </div>
    );
}

Index.layout = (page: ReactNode) => pageLayout(page);

function AddMonitor({
    action,
    submit,
    fields,
}: {
    action: string;
    submit: string;
    fields: { label: string; name: string }[];
}) {
    return (
        <Form
            action={action}
            method="post"
            resetOnSuccess
            className="mt-4 rounded-lg border border-stone-200 bg-white p-4"
        >
            {({ errors, processing }) => (
                <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                    {fields.map((field) => (
                        <label key={field.name} className="block min-w-0 flex-1 text-sm">
                            <span className="font-medium text-stone-700">{field.label}</span>
                            <input
                                name={field.name}
                                aria-invalid={errors[field.name] ? true : undefined}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2"
                            />
                            {errors[field.name] && (
                                <span className="mt-1 block text-sm text-red-700">{errors[field.name]}</span>
                            )}
                        </label>
                    ))}
                    <button
                        type="submit"
                        disabled={processing}
                        className="w-full shrink-0 rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 sm:mt-6 sm:w-auto"
                    >
                        {submit}
                    </button>
                </div>
            )}
        </Form>
    );
}

function MonitorList({
    rows,
    empty,
}: {
    rows: {
        id: number;
        href: string;
        title: string;
        label: string;
        status: string;
        remove: string;
        kind: 'address' | 'domain';
    }[];
    empty: string;
}) {
    return (
        <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
            {rows.length === 0 && <li className="px-4 py-6 text-sm text-stone-500">{empty}</li>}
            {rows.map((row) => (
                <li key={row.id} className="flex items-center justify-between gap-4 px-4 py-3">
                    <div>
                        <Link href={row.href} className="font-medium hover:underline">
                            {row.title}
                        </Link>
                        {row.label && <p className="text-sm text-stone-500">{row.label}</p>}
                    </div>
                    <div className="flex items-center gap-3">
                        <Status value={row.status} />
                        <ConfirmDelete action={row.remove} title={`Remove ${row.title}?`}>
                            <p>
                                Blocklist checks for this {row.kind} stop. Its results leave the dashboard and the
                                monitor page.
                            </p>
                        </ConfirmDelete>
                    </div>
                </li>
            ))}
        </ul>
    );
}
