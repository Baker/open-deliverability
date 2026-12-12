import { Form } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode, type RefObject } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import ConfirmSubmit from '../../components/ConfirmSubmit';
import { pageLayout } from '../../components/Layout';
import Tip, { iconButtonClass } from '../../components/Tip';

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

export type FilterStatus = 'all' | 'enabled' | 'disabled' | 'failing';

const statuses: { value: FilterStatus; label: string }[] = [
    { value: 'all', label: 'All' },
    { value: 'enabled', label: 'Enabled' },
    { value: 'disabled', label: 'Disabled' },
    { value: 'failing', label: 'Failing' },
];

export function listMatches(list: List, query: string, status: FilterStatus): boolean {
    const needle = query.trim().toLowerCase();
    if (needle) {
        const haystack = [list.name, list.zone, list.query_zone, list.delist_url].join('\n').toLowerCase();
        if (!haystack.includes(needle)) return false;
    }
    if (status === 'enabled') return list.enabled;
    if (status === 'disabled') return !list.enabled;
    if (status === 'failing') return hasIssue(list);
    return true;
}

export default function Blocklists({
    ipv4,
    ipv6,
    domains,
    problems,
}: {
    ipv4: List[];
    ipv6: List[];
    domains: List[];
    problems: Problem[];
}) {
    const [query, setQuery] = useState('');
    const [status, setStatus] = useState<FilterStatus>('all');
    const filtering = query.trim() !== '' || status !== 'all';
    const ipv4Lists = ipv4.filter((list) => listMatches(list, query, status));
    const ipv6Lists = ipv6.filter((list) => listMatches(list, query, status));
    const domainLists = domains.filter((list) => listMatches(list, query, status));
    const needle = query.trim().toLowerCase();
    const shownProblems = needle
        ? problems.filter((row) => `${row.name} ${row.zone} ${row.target} ${row.error}`.toLowerCase().includes(needle))
        : problems;

    return (
        <div>
            <div className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="font-serif text-3xl">Block lists</h1>
                    <p className="mt-2 max-w-2xl text-sm text-stone-600">
                        These lists apply to every account. A disabled list is left out of the next check. The last 24
                        hours of lookups are listed under each name.
                    </p>
                </div>
                <AddList />
            </div>
            <ListFilter query={query} status={status} onQuery={setQuery} onStatus={setStatus} />
            {ipv4Lists.length > 0 || !filtering ? (
                <ListGroup title="IPv4 lists" lists={ipv4Lists} filtered={filtering} />
            ) : null}
            {ipv6Lists.length > 0 || !filtering ? (
                <ListGroup title="IPv6 lists" lists={ipv6Lists} filtered={filtering} />
            ) : null}
            {domainLists.length > 0 || !filtering ? (
                <ListGroup title="Domain lists" lists={domainLists} filtered={filtering} />
            ) : null}
            {filtering && ipv4Lists.length === 0 && ipv6Lists.length === 0 && domainLists.length === 0 && (
                <p className="mt-8 text-sm text-stone-500">No lists match.</p>
            )}

            <h2 className="mt-12 font-serif text-2xl">Recent problems</h2>
            <p className="mt-2 text-sm text-stone-600">Errors, and lookups that took at least a second.</p>
            {problems.length === 0 ? (
                <p className="mt-4 text-sm text-stone-500">No errors or slow lookups yet.</p>
            ) : shownProblems.length === 0 ? (
                <p className="mt-4 text-sm text-stone-500">No problems match.</p>
            ) : (
                <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                    {shownProblems.map((row) => (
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
        <div className="shrink-0">
            <button
                type="button"
                onClick={() => dialog.current?.showModal()}
                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700"
            >
                Add a list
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
                    Add a list
                </h3>
                <p className="mt-3 text-sm leading-relaxed text-stone-600">
                    It is included in the next check for every account.
                </p>
                <Form
                    id={formId}
                    action="/admin/blocklists"
                    method="post"
                    errorBag="create"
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
                        <AddBody errors={errors} processing={processing} dialog={dialog} formId={formId} />
                    )}
                </Form>
            </dialog>
        </div>
    );
}

function AddBody({
    errors,
    processing,
    dialog,
    formId,
}: {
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
            <ListFields errors={errors} />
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
                    Add list
                </button>
            </div>
        </>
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
                <select name="kind" defaultValue={list?.kind ?? 'ipv4'} className={`${fieldClass} bg-white`}>
                    <option value="ipv4">IPv4</option>
                    <option value="ipv6">IPv6</option>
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

function ListFilter({
    query,
    status,
    onQuery,
    onStatus,
}: {
    query: string;
    status: FilterStatus;
    onQuery: (value: string) => void;
    onStatus: (value: FilterStatus) => void;
}) {
    return (
        <div className="mt-6 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <input
                type="search"
                value={query}
                onChange={(event) => onQuery(event.target.value)}
                placeholder="Name or zone"
                aria-label="Filter lists"
                className="w-full rounded-md border border-stone-300 bg-white px-3 py-2 text-sm sm:max-w-sm"
            />
            <div className="flex flex-wrap gap-2">
                {statuses.map((option) => (
                    <button
                        key={option.value}
                        type="button"
                        aria-pressed={status === option.value}
                        title={
                            option.value === 'failing' ? 'Enabled lists with an error rate of 30% or more' : undefined
                        }
                        onClick={() => onStatus(option.value)}
                        className={
                            status === option.value
                                ? 'rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white'
                                : 'rounded-md border border-stone-300 bg-white px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50'
                        }
                    >
                        {option.label}
                    </button>
                ))}
            </div>
        </div>
    );
}

function ListGroup({ title, lists, filtered }: { title: string; lists: List[]; filtered?: boolean }) {
    const ordered = [...lists].sort(compareLists);
    return (
        <section className="mt-8">
            <h2 className="font-serif text-2xl">
                {title}
                {filtered && <span className="ml-3 text-base text-stone-500">{lists.length}</span>}
            </h2>
            <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                {ordered.map((list) => (
                    <li key={list.id} className="flex flex-wrap items-center justify-between gap-4 px-4 py-3">
                        <div className="min-w-0">
                            <p className="font-medium">{list.name}</p>
                            <p className={`text-sm ${zoneTone(errorPercent(list))}`}>{list.zone}</p>
                            {list.query_zone && <p className="text-sm text-stone-500">Queried as {list.query_zone}</p>}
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
                                icon={list.enabled ? <PauseIcon /> : <PlayIcon />}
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
            <Tip label="Edit">
                <button
                    type="button"
                    aria-label="Edit"
                    onClick={() => dialog.current?.showModal()}
                    className={iconButtonClass()}
                >
                    <PencilIcon />
                </button>
            </Tip>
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

function Icon({ children }: { children: ReactNode }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            aria-hidden="true"
            className="size-5"
        >
            {children}
        </svg>
    );
}

function PencilIcon() {
    return (
        <Icon>
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10"
            />
        </Icon>
    );
}

function PauseIcon() {
    return (
        <Icon>
            <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 5.25v13.5m-7.5-13.5v13.5" />
        </Icon>
    );
}

function PlayIcon() {
    return (
        <Icon>
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M5.25 5.653c0-.856.917-1.398 1.667-.986l11.54 6.347a1.125 1.125 0 0 1 0 1.972l-11.54 6.347a1.125 1.125 0 0 1-1.667-.986V5.653Z"
            />
        </Icon>
    );
}

Blocklists.layout = (page: ReactNode) => pageLayout(page);
