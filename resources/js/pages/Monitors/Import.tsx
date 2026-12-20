import { Form, Link, usePoll } from '@inertiajs/react';
import { useEffect, type ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';

type GroupOption = { id: number; name: string };

type ImportRecord = {
    id: number;
    filename: string;
    status: string;
    label: string;
    ready: number;
    processed: number;
    imported: number;
    skipped: number;
    failure?: string | null;
};

type Choice = { source_line: number; raw_value: string; label: string; count: number };

type PageLink = { url: string | null; label: string; active: boolean };

type Choices = {
    data: Choice[];
    current_page: number;
    last_page: number;
    prev_page_url: string | null;
    next_page_url: string | null;
    links: PageLink[];
    total: number;
};

type Problem = { source_line: number; raw_value: string; message: string; count: number };
type ProblemGroup = { category: string; label: string; count: number; rows: Problem[] };

type Props = {
    kind: 'ip' | 'domain';
    import: ImportRecord;
    choices: Choices;
    problems: ProblemGroup[];
    groups: GroupOption[];
    back: string;
    action: string;
    review: string;
};

export default function ImportPage({ kind, import: record, choices, problems, groups, back, action, review }: Props) {
    const drafting = record.status === 'draft';
    const active = record.status === 'queued' || record.status === 'running';
    const { start, stop } = usePoll(2000, { only: ['import', 'choices', 'problems'] }, { autoStart: false });

    useEffect(() => {
        if (active) start();
        else stop();
    }, [active, start, stop]);

    const noun = kind === 'ip' ? 'IP addresses' : 'domains';
    const total = Math.max(record.status === 'draft' ? record.ready : record.ready || record.processed, 1);
    const progress = record.status === 'completed' ? 100 : Math.min(100, Math.round((record.processed / total) * 100));

    return (
        <div className="space-y-8">
            <div>
                <p className="text-sm">
                    <Link
                        href={back}
                        className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                    >
                        {noun}
                    </Link>
                </p>
                <h1 className="mt-3 font-serif text-3xl">{drafting ? `Review ${noun}` : `Importing ${noun}`}</h1>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">{record.filename}</p>
            </div>

            {!drafting && (
                <section className="rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900">
                    <div className="flex items-center justify-between gap-4 text-sm">
                        <p>
                            {record.imported} imported, {record.skipped} skipped
                        </p>
                        <p className="text-stone-500 dark:text-stone-400">{statusLabel(record.status)}</p>
                    </div>
                    <div className="mt-3 h-2 overflow-hidden rounded-full bg-stone-100 dark:bg-stone-800">
                        <div className="h-full bg-stone-900 dark:bg-stone-100" style={{ width: `${progress}%` }} />
                    </div>
                    {record.failure && <p className="mt-3 text-sm text-red-700 dark:text-red-300">{record.failure}</p>}
                    {record.status === 'completed' && (
                        <p className="mt-3 text-sm">
                            <Link href={back} className="underline">
                                Back to {noun}
                            </Link>
                        </p>
                    )}
                </section>
            )}

            {drafting && (
                <Form
                    action={action}
                    method="post"
                    className="rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
                >
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                <span className="font-medium text-stone-700 dark:text-stone-300">Label</span>
                                <input
                                    name="label"
                                    defaultValue={record.label ? displayName(record.label) : ''}
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.label && (
                                    <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                        {errors.label}
                                    </span>
                                )}
                            </label>
                            <fieldset className="mt-4">
                                <legend className="text-sm font-medium text-stone-700 dark:text-stone-300">
                                    Groups
                                </legend>
                                {groups.length === 0 ? (
                                    <p className="mt-1 text-sm text-stone-600 dark:text-stone-400">
                                        No groups yet.{' '}
                                        <Link href="/groups" className="underline">
                                            Create one
                                        </Link>
                                        .
                                    </p>
                                ) : (
                                    <ul className="mt-2 max-h-48 space-y-1 overflow-y-auto">
                                        {groups.map((group) => (
                                            <li key={group.id}>
                                                <label className="flex items-center gap-2 text-sm">
                                                    <input type="checkbox" name="group_id[]" value={group.id} />
                                                    {displayName(group.name)}
                                                </label>
                                            </li>
                                        ))}
                                    </ul>
                                )}
                            </fieldset>
                            <button
                                type="submit"
                                disabled={processing || record.ready === 0}
                                className="mt-4 rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Import
                            </button>
                        </>
                    )}
                </Form>
            )}

            <section>
                <h2 className="font-serif text-2xl">Ready to import</h2>
                <p className="mt-1 text-sm text-stone-600 dark:text-stone-400">
                    {drafting
                        ? `${record.ready} addresses or domains will be imported.`
                        : `${record.imported} imported.`}
                </p>
                <ul className="mt-3 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900">
                    {choices.data.length === 0 && (
                        <li className="px-4 py-6 text-sm text-stone-500 dark:text-stone-400">
                            Nothing left to import.
                        </li>
                    )}
                    {choices.data.map((choice) => (
                        <li key={choice.source_line} className="flex items-center justify-between gap-4 px-4 py-3">
                            <div className="min-w-0">
                                <p className="truncate font-medium">{choice.raw_value}</p>
                                <p className="text-sm text-stone-500 dark:text-stone-400">
                                    {choice.count === 1 ? '1 monitor' : `${choice.count} monitors`}
                                    {choice.label ? ` · ${displayName(choice.label)}` : ''}
                                </p>
                            </div>
                            {drafting && (
                                <Form action={`${review}/lines/${choice.source_line}`} method="delete">
                                    <button
                                        type="submit"
                                        className="text-sm text-stone-600 underline hover:text-stone-900 dark:text-stone-400 dark:hover:text-stone-100"
                                    >
                                        Remove
                                    </button>
                                </Form>
                            )}
                        </li>
                    ))}
                </ul>
                {choices.last_page > 1 && (
                    <nav className="mt-3 flex gap-3 text-sm">
                        {choices.prev_page_url && (
                            <Link href={choices.prev_page_url} className="underline">
                                Previous
                            </Link>
                        )}
                        {choices.next_page_url && (
                            <Link href={choices.next_page_url} className="underline">
                                Next
                            </Link>
                        )}
                    </nav>
                )}
            </section>

            {problems.length > 0 && (
                <section>
                    <h2 className="font-serif text-2xl">Will not be imported</h2>
                    <div className="mt-3 space-y-4">
                        {problems.map((group) => (
                            <div
                                key={group.category}
                                className="rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900"
                            >
                                <h3 className="text-sm font-medium">
                                    <span>{group.label}</span>
                                    <span> · {group.count}</span>
                                </h3>
                                <ul className="mt-2 space-y-1 text-sm text-stone-600 dark:text-stone-400">
                                    {group.rows.map((row) => (
                                        <li key={`${group.category}-${row.source_line}`}>
                                            <span>{row.raw_value || `Line ${row.source_line}`}</span>
                                            {row.count > 1 ? <span>{` · ${row.count}`}</span> : null}
                                            {row.message ? <span>{` — ${row.message}`}</span> : null}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ))}
                    </div>
                </section>
            )}
        </div>
    );
}

ImportPage.layout = (page: ReactNode) => pageLayout(page);

function statusLabel(status: string) {
    switch (status) {
        case 'queued':
            return 'Queued';
        case 'running':
            return 'Running';
        case 'completed':
            return 'Finished';
        case 'failed':
            return 'Failed';
        default:
            return status;
    }
}
