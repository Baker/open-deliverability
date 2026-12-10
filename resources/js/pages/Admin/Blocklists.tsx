import { Form } from '@inertiajs/react';
import { useEffect, useId, useRef, type ReactNode, type RefObject } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import ConfirmSubmit from '../../components/ConfirmSubmit';
import { pageLayout } from '../../components/Layout';

type List = {
    id: number;
    name: string;
    zone: string;
    kind: string;
    enabled: boolean;
    query_zone: string;
    delist_url: string;
    queries: number;
    errors: number;
    average_ms: number;
};

type Problem = {
    checked_at: string;
    name: string;
    zone: string;
    target: string;
    duration_ms: number;
    status: string;
    error: string;
};

const fieldClass = 'mt-1 block w-full rounded-md border border-stone-300 px-3 py-2';

export default function Blocklists({ ips, domains, problems }: { ips: List[]; domains: List[]; problems: Problem[] }) {
    return (
        <div>
            <h1 className="font-serif text-3xl">Block lists</h1>
            <p className="mt-2 max-w-2xl text-sm text-stone-600">
                These lists apply to every account. A disabled list is left out of the next check. The last 24 hours of
                lookups are listed under each name.
            </p>

            <AddList />
            <ListGroup title="IP lists" lists={ips} />
            <ListGroup title="Domain lists" lists={domains} />

            <h2 className="mt-12 font-serif text-2xl">Recent problems</h2>
            <p className="mt-2 text-sm text-stone-600">Errors, and lookups that took at least a second.</p>
            {problems.length === 0 ? (
                <p className="mt-4 text-sm text-stone-500">No errors or slow lookups yet.</p>
            ) : (
                <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {problems.map((row) => (
                        <li key={`${row.zone}-${row.target}-${row.checked_at}`} className="px-4 py-3 text-sm">
                            <div className="flex flex-wrap items-baseline justify-between gap-3">
                                <p>
                                    <span className="font-medium">{row.name}</span>
                                    <span className="ml-2 text-stone-500">{row.target}</span>
                                </p>
                                <p className="text-stone-500">
                                    {row.duration_ms} ms
                                    <span className="ml-3">{new Date(row.checked_at).toLocaleString()}</span>
                                </p>
                            </div>
                            <p className="mt-1 text-stone-600">
                                {row.status}
                                {row.error ? ` · ${row.error}` : ''}
                            </p>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function AddList() {
    const dialog = useRef<HTMLDialogElement>(null);
    const formId = useId();
    const titleId = useId();

    return (
        <section className="mt-8">
            <h2 className="font-serif text-2xl">Add a list</h2>
            <Form
                id={formId}
                action="/admin/blocklists"
                method="post"
                errorBag="create"
                options={{ preserveScroll: true }}
                className="mt-4 grid gap-4 rounded-lg border border-stone-200 bg-white p-5 sm:grid-cols-2"
                onKeyDown={(event) => {
                    if (
                        event.key === 'Enter' &&
                        event.target instanceof HTMLElement &&
                        event.target.tagName !== 'TEXTAREA'
                    ) {
                        event.preventDefault();
                        dialog.current?.showModal();
                    }
                }}
            >
                {({ errors, processing }) => (
                    <>
                        <ListFields errors={errors} />
                        <div className="sm:col-span-2">
                            <button
                                type="button"
                                disabled={processing}
                                onClick={() => dialog.current?.showModal()}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60"
                            >
                                Add list
                            </button>
                        </div>
                    </>
                )}
            </Form>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(28rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    Add this block list?
                </h3>
                <p className="mt-3 text-sm leading-relaxed text-stone-600">
                    It is included in the next check for every account.
                </p>
                <div className="mt-6 flex justify-end gap-3">
                    <button
                        type="button"
                        onClick={() => dialog.current?.close()}
                        className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50"
                    >
                        Cancel
                    </button>
                    <button
                        type="button"
                        onClick={() => submitForm(dialog, formId)}
                        className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700"
                    >
                        Add list
                    </button>
                </div>
            </dialog>
        </section>
    );
}

function ListFields({
    list,
    errors,
}: {
    list?: List;
    errors: Partial<Record<'name' | 'kind' | 'zone' | 'query_zone' | 'delist_url', string>>;
}) {
    return (
        <>
            <label className="text-sm">
                Name
                <input name="name" defaultValue={list?.name} className={fieldClass} />
                {errors.name && <span className="mt-1 block text-red-700">{errors.name}</span>}
            </label>
            <label className="text-sm">
                Kind
                <select name="kind" defaultValue={list?.kind ?? 'ip'} className={`${fieldClass} bg-white`}>
                    <option value="ip">IP</option>
                    <option value="domain">Domain</option>
                </select>
                {errors.kind && <span className="mt-1 block text-red-700">{errors.kind}</span>}
            </label>
            <label className="text-sm">
                Public zone
                <input name="zone" defaultValue={list?.zone} className={fieldClass} />
                {errors.zone && <span className="mt-1 block text-red-700">{errors.zone}</span>}
            </label>
            <label className="text-sm">
                Query zone
                <input name="query_zone" defaultValue={list?.query_zone} className={fieldClass} />
                {errors.query_zone && <span className="mt-1 block text-red-700">{errors.query_zone}</span>}
            </label>
            <label className="text-sm sm:col-span-2">
                Delist URL
                <input name="delist_url" defaultValue={list?.delist_url} className={fieldClass} />
                <span className="mt-1 block text-stone-500">{'{target}'} becomes the IP or domain.</span>
                {errors.delist_url && <span className="mt-1 block text-red-700">{errors.delist_url}</span>}
            </label>
        </>
    );
}

function ListGroup({ title, lists }: { title: string; lists: List[] }) {
    const ordered = [...lists].sort(compareLists);
    return (
        <section className="mt-10">
            <h2 className="font-serif text-2xl">{title}</h2>
            <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                {ordered.map((list) => (
                    <li key={list.id} className="flex flex-wrap items-center justify-between gap-4 px-4 py-3">
                        <div className="min-w-0">
                            <p className="font-medium">{list.name}</p>
                            <p className={`text-sm ${zoneTone(errorPercent(list))}`}>{list.zone}</p>
                            {list.query_zone && <p className="text-sm text-stone-500">Queried as {list.query_zone}</p>}
                            {list.delist_url && <p className="truncate text-sm text-stone-500">{list.delist_url}</p>}
                            <p className="mt-1 text-sm text-stone-500">
                                {list.queries === 0
                                    ? 'No lookups in the last 24 hours'
                                    : `${list.queries} lookups · ${list.errors} errors · ${list.average_ms} ms average`}
                            </p>
                        </div>
                        <div className="flex flex-wrap items-center gap-3">
                            <EditList list={list} />
                            <ConfirmDelete action={`/admin/blocklists/${list.id}`} title={`Remove ${list.name}?`}>
                                <p>This list is deleted for every account, including the checks stored for it.</p>
                            </ConfirmDelete>
                            <ConfirmSubmit
                                action={`/admin/blocklists/${list.id}`}
                                title={list.enabled ? `Disable ${list.name}?` : `Enable ${list.name}?`}
                                label={list.enabled ? 'Disable' : 'Enable'}
                                confirm={list.enabled ? 'Disable' : 'Enable'}
                                danger={list.enabled}
                                fields={{ enabled: list.enabled ? 'false' : 'true' }}
                            >
                                <p>
                                    {list.enabled
                                        ? `${list.zone} is left out of the next check for every account. Results already stored stay.`
                                        : `${list.zone} is included in the next check for every account.`}
                                </p>
                            </ConfirmSubmit>
                        </div>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function EditList({ list }: { list: List }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const formId = useId();
    const titleId = useId();

    return (
        <>
            <button
                type="button"
                onClick={() => dialog.current?.showModal()}
                className="rounded-md border border-stone-300 px-3 py-1.5 text-sm hover:bg-stone-50"
            >
                Edit
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(36rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h3 id={titleId} className="font-serif text-2xl">
                    Edit {list.name}?
                </h3>
                <p className="mt-3 text-sm leading-relaxed text-stone-600">
                    The public zone is what customers see. A query zone replaces it for the DNS lookup only.
                </p>
                <Form
                    id={formId}
                    action={`/admin/blocklists/${list.id}/edit`}
                    method="post"
                    errorBag={`edit-${list.id}`}
                    options={{ preserveScroll: true }}
                    className="mt-4 grid gap-4 sm:grid-cols-2"
                    onKeyDown={(event) => {
                        if (
                            event.key === 'Enter' &&
                            event.target instanceof HTMLElement &&
                            event.target.tagName !== 'TEXTAREA'
                        ) {
                            event.preventDefault();
                            submitForm(dialog, formId);
                        }
                    }}
                >
                    {({ errors, processing }) => (
                        <EditBody list={list} errors={errors} processing={processing} dialog={dialog} formId={formId} />
                    )}
                </Form>
            </dialog>
        </>
    );
}

function EditBody({
    list,
    errors,
    processing,
    dialog,
    formId,
}: {
    list: List;
    errors: Partial<Record<'name' | 'kind' | 'zone' | 'query_zone' | 'delist_url', string>>;
    processing: boolean;
    dialog: RefObject<HTMLDialogElement | null>;
    formId: string;
}) {
    const message = Object.values(errors).filter(Boolean).join(' ');
    useEffect(() => {
        if (message && dialog.current && !dialog.current.open) dialog.current.showModal();
    }, [message, dialog]);

    return (
        <>
            <ListFields list={list} errors={errors} />
            <div className="flex justify-end gap-3 sm:col-span-2">
                <button
                    type="button"
                    onClick={() => dialog.current?.close()}
                    className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50"
                >
                    Cancel
                </button>
                <button
                    type="button"
                    disabled={processing}
                    onClick={() => submitForm(dialog, formId)}
                    className="rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-60"
                >
                    Save
                </button>
            </div>
        </>
    );
}

function submitForm(dialog: RefObject<HTMLDialogElement | null>, formId: string) {
    const top = window.scrollY;
    dialog.current?.close();
    window.scrollTo(0, top);
    const form = document.getElementById(formId);
    if (form instanceof HTMLFormElement) form.requestSubmit();
}

function compareLists(a: List, b: List): number {
    const aIssue = hasIssue(a);
    const bIssue = hasIssue(b);
    if (aIssue !== bIssue) return aIssue ? -1 : 1;
    return a.name.localeCompare(b.name, undefined, { sensitivity: 'base' });
}

function hasIssue(list: List): boolean {
    const percent = errorPercent(list);
    return list.enabled && percent != null && percent >= 30;
}

function errorPercent(list: List): number | null {
    if (list.queries === 0) return null;
    return Math.round((list.errors / list.queries) * 100);
}

function zoneTone(percent: number | null): string {
    if (percent == null) return 'text-stone-500';
    if (percent >= 60) return 'font-medium text-red-700';
    if (percent >= 30) return 'font-medium text-amber-700';
    return 'text-stone-500';
}

Blocklists.layout = (page: ReactNode) => pageLayout(page);
