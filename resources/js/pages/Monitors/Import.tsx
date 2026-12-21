import { Form, Link, usePoll } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type CSSProperties, type ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import Tip, { iconButtonClass } from '../../components/Tip';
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

type Choice = {
    source_line: number;
    raw_value: string;
    value?: string;
    label: string;
    group_id?: number | null;
    group_name?: string;
    count: number;
};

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

type Problem = { source_line: number; raw_value: string; value?: string; message: string; count: number };
type ProblemGroup = { category: string; label: string; count: number; rows: Problem[] };

type Props = {
    kind: 'ip' | 'domain';
    import: ImportRecord;
    choices: Choices;
    problems: ProblemGroup[];
    groups: GroupOption[];
    back: string;
    history: string;
    action: string;
    review: string;
};

const headClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
const cellClass =
    'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm dark:border-white/5';

export default function ImportPage({
    kind,
    import: record,
    choices,
    problems,
    groups,
    back,
    history,
    action,
    review,
}: Props) {
    const drafting = record.status === 'draft';
    const active = record.status === 'queued' || record.status === 'running';
    const { start, stop } = usePoll(2000, { only: ['import', 'choices', 'problems'] }, { autoStart: false });
    const [selected, setSelected] = useState<number | null>(null);
    const [editing, setEditing] = useState<Choice | null>(null);

    useEffect(() => {
        if (active) start();
        else stop();
    }, [active, start, stop]);

    const noun = kind === 'ip' ? 'IP addresses' : 'domains';
    const valueHeading = kind === 'ip' ? 'IP' : 'Domain';
    const total = Math.max(record.status === 'draft' ? record.ready : record.ready || record.processed, 1);
    const progress = record.status === 'completed' ? 100 : Math.min(100, Math.round((record.processed / total) * 100));
    const skipped = problems.reduce((sum, group) => sum + group.count, 0);

    return (
        <div className="flex flex-col gap-8">
            <div>
                <p className="flex flex-wrap gap-x-4 gap-y-1 text-base sm:text-sm">
                    <Link
                        href={back}
                        className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                    >
                        {noun}
                    </Link>
                    <Link
                        href={history}
                        className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                    >
                        Import history
                    </Link>
                </p>
                <h1 className="mt-3 font-serif text-3xl tracking-tight text-balance">
                    {drafting ? `Review ${noun}` : `Importing ${noun}`}
                </h1>
                <p className="mt-2 text-base text-stone-600 sm:text-sm dark:text-stone-400">{record.filename}</p>
            </div>

            {!drafting && (
                <section className="rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900">
                    <div className="flex items-center justify-between gap-4 text-base sm:text-sm">
                        <p>
                            {record.imported} imported, {record.skipped} skipped
                        </p>
                        <p className="text-stone-500 dark:text-stone-400">{statusLabel(record.status)}</p>
                    </div>
                    <div className="mt-3 h-2 overflow-hidden rounded-full bg-stone-100 dark:bg-stone-800">
                        <div
                            className="h-full w-(--progress) bg-stone-900 dark:bg-stone-100"
                            style={{ '--progress': `${progress}%` } as CSSProperties}
                        />
                    </div>
                    {record.failure && (
                        <p className="mt-3 text-base text-red-700 sm:text-sm dark:text-red-300">{record.failure}</p>
                    )}
                    {record.status === 'completed' && (
                        <p className="mt-3 text-base sm:text-sm">
                            <Link href={back} className="underline">
                                Back to {noun}
                            </Link>
                        </p>
                    )}
                </section>
            )}

            {drafting && (
                <Form action={action} method="post">
                    {({ processing }) => (
                        <button
                            type="submit"
                            disabled={processing || record.ready === 0}
                            className="rounded-md bg-stone-900 px-3 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
                            Import
                        </button>
                    )}
                </Form>
            )}

            <section className="flex flex-col gap-3">
                <div>
                    <h2 className="font-serif text-2xl tracking-tight">Ready to import</h2>
                    <p className="mt-1 text-base text-stone-600 sm:text-sm dark:text-stone-400">
                        {drafting
                            ? `${record.ready} addresses or domains will be imported.`
                            : `${record.imported} imported.`}
                    </p>
                </div>
                {choices.data.length === 0 ? (
                    <p className="text-base text-stone-500 sm:text-sm dark:text-stone-400">Nothing left to import.</p>
                ) : (
                    <DataTable>
                        <thead>
                            <tr>
                                {drafting && (
                                    <th className={headClass}>
                                        <span className="sr-only">Select</span>
                                    </th>
                                )}
                                <th className={headClass}>{valueHeading}</th>
                                <th className={headClass}>Label</th>
                                <th className={headClass}>Group</th>
                                {drafting && (
                                    <th className={`${headClass} text-right`}>
                                        <span className="sr-only">Actions</span>
                                    </th>
                                )}
                            </tr>
                        </thead>
                        <tbody>
                            {choices.data.map((choice) => {
                                const value = choice.value || choice.raw_value;
                                const isSelected = selected === choice.source_line;
                                return (
                                    <tr
                                        key={choice.source_line}
                                        className={isSelected ? 'bg-stone-100 dark:bg-stone-800' : undefined}
                                    >
                                        {drafting && (
                                            <td className={cellClass}>
                                                <input
                                                    type="checkbox"
                                                    checked={isSelected}
                                                    aria-label={`Select ${value}`}
                                                    onChange={() => setSelected(isSelected ? null : choice.source_line)}
                                                    className="size-4 rounded border-stone-300 dark:border-stone-600"
                                                />
                                            </td>
                                        )}
                                        <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                            <div className="flex flex-col">
                                                <span>{value}</span>
                                                {choice.count > 1 && (
                                                    <span className="font-normal text-stone-500 dark:text-stone-400">
                                                        {choice.count} monitors
                                                    </span>
                                                )}
                                            </div>
                                        </td>
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {choice.label ? displayName(choice.label) : '—'}
                                        </td>
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {choice.group_name ? displayName(choice.group_name) : '—'}
                                        </td>
                                        {drafting && (
                                            <td className={`${cellClass} text-right`}>
                                                <div className="flex items-center justify-end gap-2">
                                                    {isSelected && (
                                                        <Tip label="Edit">
                                                            <button
                                                                type="button"
                                                                aria-label={`Edit ${value}`}
                                                                onClick={() => setEditing(choice)}
                                                                className={`relative ${iconButtonClass()}`}
                                                            >
                                                                <span
                                                                    className="absolute top-1/2 left-1/2 size-[max(100%,3rem)] -translate-1/2 pointer-fine:hidden"
                                                                    aria-hidden="true"
                                                                />
                                                                <Cog />
                                                            </button>
                                                        </Tip>
                                                    )}
                                                    <Form
                                                        action={`${review}/lines/${choice.source_line}`}
                                                        method="delete"
                                                    >
                                                        <button
                                                            type="submit"
                                                            className="text-sm text-stone-600 underline hover:text-stone-900 dark:text-stone-400 dark:hover:text-stone-100"
                                                        >
                                                            Remove
                                                        </button>
                                                    </Form>
                                                </div>
                                            </td>
                                        )}
                                    </tr>
                                );
                            })}
                        </tbody>
                    </DataTable>
                )}
                {choices.last_page > 1 && (
                    <nav className="flex gap-3 text-base sm:text-sm">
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
                <section className="flex flex-col gap-3">
                    <div>
                        <h2 className="font-serif text-2xl tracking-tight">Will not be imported</h2>
                        <p className="mt-1 text-base text-stone-600 sm:text-sm dark:text-stone-400">
                            {skipped === 1 ? '1 row stays off the list.' : `${skipped} rows stay off the list.`}
                        </p>
                    </div>
                    <DataTable>
                        <thead>
                            <tr>
                                <th className={headClass}>{valueHeading}</th>
                                <th className={headClass}>Problem</th>
                                <th className={headClass}>Detail</th>
                            </tr>
                        </thead>
                        <tbody>
                            {problems.flatMap((group) =>
                                group.rows.map((row) => {
                                    const value = row.value || row.raw_value || `Line ${row.source_line}`;
                                    return (
                                        <tr key={`${group.category}-${row.source_line}`}>
                                            <td
                                                className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}
                                            >
                                                {value}
                                            </td>
                                            <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                                {group.label}
                                                {row.count > 1 ? ` · ${row.count}` : ''}
                                            </td>
                                            <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                                {row.message}
                                            </td>
                                        </tr>
                                    );
                                }),
                            )}
                        </tbody>
                    </DataTable>
                </section>
            )}

            {editing && (
                <LineDialog
                    choice={editing}
                    groups={groups}
                    action={`${review}/lines/${editing.source_line}`}
                    onClose={() => setEditing(null)}
                />
            )}
        </div>
    );
}

ImportPage.layout = (page: ReactNode) => pageLayout(page);

function DataTable({ children }: { children: ReactNode }) {
    return (
        <div className="-mx-6 -my-2 overflow-x-auto whitespace-nowrap">
            <div className="inline-block min-w-full px-6 py-2 align-middle">
                <table className="w-full text-left">{children}</table>
            </div>
        </div>
    );
}

function LineDialog({
    choice,
    groups,
    action,
    onClose,
}: {
    choice: Choice;
    groups: GroupOption[];
    action: string;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleId = useId();
    const [groupChoice, setGroupChoice] = useState(choice.group_id ? String(choice.group_id) : '');
    const value = choice.value || choice.raw_value;

    useEffect(() => {
        dialog.current?.showModal();
    }, []);

    return (
        <dialog
            ref={dialog}
            aria-labelledby={titleId}
            className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60"
            onClose={onClose}
        >
            <h3 id={titleId} className="font-serif text-2xl tracking-tight">
                Edit {value}
            </h3>
            <Form
                action={action}
                method="post"
                options={{ preserveScroll: true }}
                onSuccess={onClose}
                className="mt-4 flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <label className="block text-base sm:text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">Label</span>
                            <input
                                name="label"
                                defaultValue={choice.label ? displayName(choice.label) : ''}
                                aria-invalid={errors.label ? true : undefined}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 max-sm:text-base dark:border-stone-700 dark:bg-stone-950"
                            />
                            {errors.label && (
                                <span className="mt-1 block text-base text-red-700 sm:text-sm dark:text-red-300">
                                    {errors.label}
                                </span>
                            )}
                        </label>
                        <label className="block text-base sm:text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">Group</span>
                            <select
                                aria-label="Group"
                                name={groupChoice !== '' && groupChoice !== 'new' ? 'group_id' : undefined}
                                value={groupChoice}
                                onChange={(event) => setGroupChoice(event.target.value)}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 max-sm:text-base dark:border-stone-700 dark:bg-stone-950"
                            >
                                <option value="">No group</option>
                                {groups.map((group) => (
                                    <option key={group.id} value={group.id}>
                                        {displayName(group.name)}
                                    </option>
                                ))}
                                <option value="new">Add a group</option>
                            </select>
                            {errors.group_id && (
                                <span className="mt-1 block text-base text-red-700 sm:text-sm dark:text-red-300">
                                    {errors.group_id}
                                </span>
                            )}
                        </label>
                        {groupChoice === 'new' && (
                            <label className="block text-base sm:text-sm">
                                <span className="font-medium text-stone-700 dark:text-stone-300">New group</span>
                                <input
                                    name="group_name"
                                    aria-invalid={errors.group_name ? true : undefined}
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 max-sm:text-base dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.group_name && (
                                    <span className="mt-1 block text-base text-red-700 sm:text-sm dark:text-red-300">
                                        {errors.group_name}
                                    </span>
                                )}
                            </label>
                        )}
                        <div className="mt-2 flex justify-end gap-3">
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
                                Save
                            </button>
                        </div>
                    </>
                )}
            </Form>
        </dialog>
    );
}

function Cog() {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            aria-hidden="true"
            className="size-5"
        >
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.325.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 0 1 1.37.49l1.296 2.247a1.125 1.125 0 0 1-.26 1.431l-1.003.827c-.293.241-.438.613-.43.992a7.723 7.723 0 0 1 0 .255c-.008.378.137.75.43.991l1.004.827c.424.35.534.955.26 1.43l-1.298 2.247a1.125 1.125 0 0 1-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.47 6.47 0 0 1-.22.128c-.331.183-.581.495-.644.869l-.213 1.281c-.09.543-.56.94-1.11.94h-2.594c-.55 0-1.019-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 0 1-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 0 1-1.369-.49l-1.297-2.247a1.125 1.125 0 0 1 .26-1.431l1.004-.827c.292-.24.437-.613.43-.991a6.932 6.932 0 0 1 0-.255c.007-.38-.138-.751-.43-.992l-1.004-.827a1.125 1.125 0 0 1-.26-1.43l1.297-2.247a1.125 1.125 0 0 1 1.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.086.22-.128.332-.183.582-.495.644-.869l.214-1.28Z"
            />
            <path strokeLinecap="round" strokeLinejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" />
        </svg>
    );
}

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
