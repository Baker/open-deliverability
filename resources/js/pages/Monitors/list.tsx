import { Form, Link } from '@inertiajs/react';

import ConfirmDelete from '../../components/ConfirmDelete';
import ImportDialog from '../../components/ImportDialog';
import Status from '../../components/Status';
import { displayName } from '../../displayName';

export type PageLink = { url: string | null; label: string; active: boolean };

export type Paginator<T> = {
    data: T[];
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
    total: number;
};

export type ImportBanner = {
    id: number;
    status: string;
    imported: number;
    skipped: number;
    filename: string;
};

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
            className="mt-4 rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5"
        >
            {({ errors, processing }) => (
                <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                    {fields.map((field) => (
                        <label key={field.name} className="block min-w-0 flex-1 text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">{field.label}</span>
                            <input
                                name={field.name}
                                aria-invalid={errors[field.name] ? true : undefined}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                            />
                            {errors[field.name] && (
                                <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                    {errors[field.name]}
                                </span>
                            )}
                        </label>
                    ))}
                    <div className="flex w-full shrink-0 flex-col gap-2 sm:mt-6 sm:w-auto sm:flex-row">
                        <button
                            type="submit"
                            disabled={processing}
                            className="w-full rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 sm:w-auto dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
                            {submit}
                        </button>
                    </div>
                </div>
            )}
        </Form>
    );
}

export function ImportBannerNotice({
    record,
    href,
    dismiss,
}: {
    record: ImportBanner | null;
    href: string;
    dismiss: string;
}) {
    if (!record) return null;
    const text =
        record.status === 'draft'
            ? `Review the import of ${record.filename}.`
            : record.status === 'completed'
              ? `Import finished. ${record.imported} imported, ${record.skipped} skipped.`
              : record.status === 'failed'
                ? `Import of ${record.filename} failed.`
                : `Importing ${record.filename}.`;
    return (
        <div className="mt-4 flex items-start justify-between gap-4 rounded-md border border-stone-200 bg-white px-4 py-3 text-sm dark:border-stone-800 dark:bg-stone-900">
            <p>
                {text}{' '}
                <Link href={href} className="underline">
                    View import
                </Link>
            </p>
            <Form action={dismiss} method="post">
                <button
                    type="submit"
                    className="shrink-0 text-stone-500 underline hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                >
                    Dismiss
                </button>
            </Form>
        </div>
    );
}

export function ImportButton({ action, title }: { action: string; title: string }) {
    return <ImportDialog action={action} title={title} />;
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
        <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
            {rows.length === 0 && <li className="px-4 py-6 text-sm text-stone-500 dark:text-stone-400">{empty}</li>}
            {rows.map((row) => (
                <li key={row.id} className="flex items-center justify-between gap-4 px-4 py-3">
                    <div className="flex min-w-0 items-center gap-2">
                        <Link href={row.href} className="min-w-0 truncate font-medium hover:underline">
                            {row.title}
                        </Link>
                        {row.label && (
                            <span className="max-w-40 shrink-0 truncate rounded-full bg-stone-100 px-2 py-0.5 text-sm font-medium text-stone-700 dark:bg-stone-800 dark:text-stone-300">
                                {displayName(row.label)}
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

export function Pager({ page }: { page: Paginator<unknown> }) {
    if (page.last_page <= 1) return null;
    return (
        <nav className="mt-3 flex gap-3 text-sm">
            {page.prev_page_url && (
                <Link href={page.prev_page_url} className="underline">
                    Previous
                </Link>
            )}
            {page.next_page_url && (
                <Link href={page.next_page_url} className="underline">
                    Next
                </Link>
            )}
        </nav>
    );
}
