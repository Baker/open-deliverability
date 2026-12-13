import { Form, Link } from '@inertiajs/react';

import ConfirmDelete from '../../components/ConfirmDelete';
import Status from '../../components/Status';

export function AddMonitor({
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

export function MonitorList({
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
                    <div className="flex min-w-0 items-center gap-2">
                        <Link href={row.href} className="min-w-0 truncate font-medium hover:underline">
                            {row.title}
                        </Link>
                        {row.label && (
                            <span className="max-w-40 shrink-0 truncate rounded-full bg-stone-100 px-2 py-0.5 text-sm font-medium text-stone-700">
                                {row.label}
                            </span>
                        )}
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
