import { PencilIcon } from '@heroicons/react/16/solid';
import { Form, Link, usePoll } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type CSSProperties, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import DataTable from '../../components/DataTable';
import { pageLayout } from '../../components/Layout';
import SelectChevron, { selectWrapClass } from '../../components/SelectChevron';
import Tip, { iconButtonClass } from '../../components/Tip';
import { displayName } from '../../displayName';
import {
    compactPrimaryButtonClass,
    compactSecondaryButtonClass,
    dialogSmClass,
    errorClass,
    fieldClass,
    iconClass,
    pageClass,
    pageTitleClass,
    panelClass,
    primaryButtonClass,
    sectionTitleClass,
    selectClass,
    tableCellClass,
    tableHeadClass,
} from '../../ui';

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

const headClass = tableHeadClass;
const cellClass = tableCellClass;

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
        <div className={pageClass}>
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
                <h1 className={`mt-3 ${pageTitleClass}`}>
                    {drafting ? `Review ${noun}` : `Importing ${noun}`}
                </h1>
                <p className="mt-2 text-base text-stone-600 sm:text-sm dark:text-stone-400">{record.filename}</p>
            </div>

            {!drafting && (
                <section className={`${panelClass} flex flex-col gap-3`}>
                    <div className="flex items-center justify-between gap-4 text-base sm:text-sm">
                        <p>
                            {record.imported} imported, {record.skipped} skipped
                        </p>
                        <p className="text-stone-500 dark:text-stone-400">{statusLabel(record.status)}</p>
                    </div>
                    <div className="h-2 overflow-hidden rounded-full bg-stone-100 dark:bg-stone-800">
                        <div
                            className="h-full w-(--progress) bg-stone-900 dark:bg-stone-100"
                            style={{ '--progress': `${progress}%` } as CSSProperties}
                        />
                    </div>
                    {record.failure && (
                        <p className="text-base text-red-700 sm:text-sm dark:text-red-300">{record.failure}</p>
                    )}
                    {record.status === 'completed' && (
                        <p className="text-base sm:text-sm">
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
                            className={primaryButtonClass}
                        >
                            Import
                        </button>
                    )}
                </Form>
            )}

            <section className="flex flex-col gap-3">
                <div>
                    <h2 className={sectionTitleClass}>Ready to import</h2>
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
                                                    className="size-4 rounded border-stone-950/20 dark:border-white/20"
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
                                                                <PencilIcon aria-hidden="true" className={iconClass} />
                                                            </button>
                                                        </Tip>
                                                    )}
                                                    <ConfirmDelete
                                                        action={`${review}/lines/${choice.source_line}`}
                                                        title={`Remove ${value}?`}
                                                        label={`Remove ${value}`}
                                                    >
                                                        <p>This row leaves the import. It will not become a monitor.</p>
                                                    </ConfirmDelete>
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
                        <h2 className={sectionTitleClass}>Will not be imported</h2>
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
            className={dialogSmClass}
            onClose={onClose}
        >
            <h3 id={titleId} className={sectionTitleClass}>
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
                                className={`mt-1 ${fieldClass}`}
                            />
                            {errors.label && <span className={errorClass}>{errors.label}</span>}
                        </label>
                        <label className="block text-base sm:text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">Group</span>
                            <span className={`mt-1 ${selectWrapClass}`}>
                                <select
                                    aria-label="Group"
                                    name={groupChoice !== '' && groupChoice !== 'new' ? 'group_id' : undefined}
                                    value={groupChoice}
                                    onChange={(event) => setGroupChoice(event.target.value)}
                                    className={`${selectClass} col-span-full row-start-1 mt-0`}
                                >
                                    <option value="">No group</option>
                                    {groups.map((group) => (
                                        <option key={group.id} value={group.id}>
                                            {displayName(group.name)}
                                        </option>
                                    ))}
                                    <option value="new">Add a group</option>
                                </select>
                                <SelectChevron />
                            </span>
                            {errors.group_id && <span className={errorClass}>{errors.group_id}</span>}
                        </label>
                        {groupChoice === 'new' && (
                            <label className="block text-base sm:text-sm">
                                <span className="font-medium text-stone-700 dark:text-stone-300">New group</span>
                                <input
                                    name="group_name"
                                    aria-invalid={errors.group_name ? true : undefined}
                                    className={`mt-1 ${fieldClass}`}
                                />
                                {errors.group_name && <span className={errorClass}>{errors.group_name}</span>}
                            </label>
                        )}
                        <div className="mt-2 flex justify-end gap-3">
                            <button
                                type="button"
                                onClick={() => dialog.current?.close()}
                                className={compactSecondaryButtonClass}
                            >
                                Cancel
                            </button>
                            <button
                                type="submit"
                                disabled={processing}
                                className={compactPrimaryButtonClass}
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
