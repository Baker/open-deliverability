import { Form, Link } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import EditorDialog from '../../components/EditorDialog';
import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';
import { displayName } from '../../displayName';

type IP = { id: number; label: string; address: string; last_status: string };
type Domain = { id: number; label: string; domain: string; last_status: string };

type Props = {
    group: { id: number; name: string; description?: string | null; ips: IP[]; domains: Domain[] };
    available_ips: IP[];
    available_domains: Domain[];
};

export default function Show({ group, available_ips, available_domains }: Props) {
    return (
        <div className="space-y-12">
            <div>
                <p className="text-sm">
                    <Link
                        href="/groups"
                        className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                    >
                        Groups
                    </Link>
                </p>
                <div className="mt-3 flex items-start justify-between gap-4">
                    <div className="min-w-0">
                        <h1 className="font-serif text-3xl">{displayName(group.name)}</h1>
                        {group.description && (
                            <p className="mt-2 max-w-xl text-sm leading-6 whitespace-pre-wrap text-pretty text-stone-600 dark:text-stone-400">
                                {group.description}
                            </p>
                        )}
                    </div>
                    <div className="flex shrink-0 items-center gap-2">
                        <EditorDialog title="Edit group" action={`/groups/${group.id}`}>
                            {({ errors }) => (
                                <>
                                    <label className="block text-sm">
                                        <span className="font-medium text-stone-700 dark:text-stone-300">Name</span>
                                        <input
                                            key={group.name}
                                            name="name"
                                            defaultValue={displayName(group.name)}
                                            aria-invalid={errors.name ? true : undefined}
                                            className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                        />
                                        {errors.name && (
                                            <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                                {errors.name}
                                            </span>
                                        )}
                                    </label>
                                    <label className="mt-3 block text-sm">
                                        <span className="font-medium text-stone-700 dark:text-stone-300">
                                            Description
                                        </span>
                                        <textarea
                                            key={group.description ?? ''}
                                            name="description"
                                            rows={4}
                                            defaultValue={group.description ?? ''}
                                            aria-invalid={errors.description ? true : undefined}
                                            className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                        />
                                        {errors.description && (
                                            <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                                {errors.description}
                                            </span>
                                        )}
                                    </label>
                                </>
                            )}
                        </EditorDialog>
                        <ConfirmDelete action={`/groups/${group.id}`} title={`Delete ${displayName(group.name)}?`}>
                            <p>The group goes away. Its IP addresses and domains stay on Monitors.</p>
                        </ConfirmDelete>
                    </div>
                </div>
            </div>

            <section>
                <h2 className="font-serif text-2xl">IP addresses</h2>
                <AddMember
                    key={memberKey(available_ips)}
                    action={`/groups/${group.id}/ips`}
                    field="monitored_ip_id"
                    submit="Add IP"
                    placeholder="Choose an IP"
                    catalog="/monitored-ips"
                    options={available_ips.map((ip) => ({
                        id: ip.id,
                        label: ip.label ? `${ip.address}, ${displayName(ip.label)}` : ip.address,
                    }))}
                    empty={
                        group.ips.length === 0
                            ? 'Add IP addresses on'
                            : 'Every monitored IP is in this group. Add another on'
                    }
                />
                <MemberList
                    rows={group.ips.map((ip) => ({
                        id: ip.id,
                        href: `/monitored-ips/${ip.id}`,
                        title: ip.address,
                        label: ip.label,
                        status: ip.last_status,
                        remove: `/groups/${group.id}/ips/${ip.id}`,
                    }))}
                    empty="No IP addresses in this group."
                />
            </section>

            <section>
                <h2 className="font-serif text-2xl">Domains</h2>
                <AddMember
                    key={memberKey(available_domains)}
                    action={`/groups/${group.id}/domains`}
                    field="monitored_domain_id"
                    submit="Add domain"
                    placeholder="Choose a domain"
                    catalog="/monitored-domains"
                    options={available_domains.map((domain) => ({
                        id: domain.id,
                        label: domain.label ? `${domain.domain}, ${displayName(domain.label)}` : domain.domain,
                    }))}
                    empty={
                        group.domains.length === 0
                            ? 'Add domains on'
                            : 'Every monitored domain is in this group. Add another on'
                    }
                />
                <MemberList
                    rows={group.domains.map((domain) => ({
                        id: domain.id,
                        href: `/monitored-domains/${domain.id}`,
                        title: domain.domain,
                        label: domain.label,
                        status: domain.last_status,
                        remove: `/groups/${group.id}/domains/${domain.id}`,
                    }))}
                    empty="No domains in this group."
                />
            </section>
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);

function memberKey(rows: { id: number }[]) {
    return rows
        .map((row) => row.id)
        .sort((a, b) => a - b)
        .join(',');
}

function AddMember({
    action,
    field,
    submit,
    placeholder,
    catalog,
    options,
    empty,
}: {
    action: string;
    field: string;
    submit: string;
    placeholder: string;
    catalog: string;
    options: { id: number; label: string }[];
    empty: string;
}) {
    const [selected, setSelected] = useState<number[]>([]);
    const chosen = selected.filter((id) => options.some((option) => option.id === id));

    if (options.length === 0) {
        return (
            <p className="mt-4 text-sm text-stone-600 dark:text-stone-400">
                {empty}{' '}
                <Link href={catalog} className="underline hover:text-stone-800 dark:hover:text-stone-200">
                    Monitors
                </Link>
                .
            </p>
        );
    }

    return (
        <Form
            action={action}
            method="post"
            className="mt-4 rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5"
        >
            {({ errors, processing }) => (
                <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                    <MemberPicker
                        field={field}
                        placeholder={placeholder}
                        options={options}
                        selected={chosen}
                        onChange={setSelected}
                        error={errors[field]}
                    />
                    <button
                        type="submit"
                        disabled={processing || chosen.length === 0}
                        className="w-full shrink-0 rounded-md border border-stone-900 bg-stone-900 px-4 py-2 text-sm text-white hover:border-stone-700 hover:bg-stone-700 disabled:opacity-60 sm:mt-6 sm:w-auto dark:border-stone-100 dark:hover:border-stone-300 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                    >
                        {submit}
                    </button>
                </div>
            )}
        </Form>
    );
}

function MemberPicker({
    field,
    placeholder,
    options,
    selected,
    onChange,
    error,
}: {
    field: string;
    placeholder: string;
    options: { id: number; label: string }[];
    selected: number[];
    onChange: (ids: number[]) => void;
    error?: string;
}) {
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const root = useRef<HTMLDivElement>(null);
    const listId = useId();
    const labelId = useId();
    const needle = query.trim().toLowerCase();
    const matches = needle ? options.filter((option) => option.label.toLowerCase().includes(needle)) : options;
    const summary = selected.length === 0 ? placeholder : `${selected.length} selected`;
    const picks = selected.flatMap((id) => {
        const option = options.find((item) => item.id === id);
        return option ? [option] : [];
    });

    useEffect(() => {
        if (!open) return;
        function onPointer(event: MouseEvent) {
            if (!root.current?.contains(event.target as Node)) setOpen(false);
        }
        function onKey(event: KeyboardEvent) {
            if (event.key === 'Escape') setOpen(false);
        }
        document.addEventListener('mousedown', onPointer);
        document.addEventListener('keydown', onKey);
        return () => {
            document.removeEventListener('mousedown', onPointer);
            document.removeEventListener('keydown', onKey);
        };
    }, [open]);

    function toggle(id: number) {
        onChange(selected.includes(id) ? selected.filter((item) => item !== id) : [...selected, id]);
    }

    return (
        <div ref={root} className="block min-w-0 flex-1 text-sm">
            <span id={labelId} className="font-medium text-stone-700 dark:text-stone-300">
                {placeholder}
            </span>
            <div className="relative mt-1">
                <button
                    type="button"
                    aria-labelledby={labelId}
                    aria-expanded={open}
                    aria-controls={listId}
                    onClick={() => setOpen((value) => !value)}
                    className="flex w-full items-center justify-between gap-3 rounded-md border border-stone-300 bg-white py-2 pr-3 pl-3 text-left dark:border-stone-700 dark:bg-stone-950"
                >
                    <span className={selected.length === 0 ? 'text-stone-500 dark:text-stone-400' : ''}>{summary}</span>
                    <Chevron />
                </button>
                {open && (
                    <div className="absolute top-full right-0 left-0 z-20 mt-1 overflow-hidden rounded-md border border-stone-200 bg-white shadow-lg dark:border-stone-800 dark:bg-stone-900 dark:shadow-none dark:inset-ring dark:inset-ring-white/5">
                        <input
                            type="text"
                            value={query}
                            autoFocus
                            autoComplete="off"
                            aria-label="Search"
                            placeholder="Search"
                            onChange={(event) => setQuery(event.target.value)}
                            className="w-full border-b border-stone-200 bg-white px-3 py-2 outline-none dark:border-stone-800 dark:bg-stone-950"
                        />
                        <ul id={listId} className="max-h-60 overflow-y-auto py-1">
                            {matches.length === 0 && (
                                <li className="px-3 py-2 text-stone-500 dark:text-stone-400">No matches.</li>
                            )}
                            {matches.map((option) => (
                                <li key={option.id}>
                                    <label className="flex cursor-pointer items-center gap-2 px-3 py-2 hover:bg-stone-50 dark:hover:bg-stone-800">
                                        <input
                                            type="checkbox"
                                            checked={selected.includes(option.id)}
                                            onChange={() => toggle(option.id)}
                                        />
                                        {option.label}
                                    </label>
                                </li>
                            ))}
                        </ul>
                    </div>
                )}
            </div>
            {picks.length > 0 && (
                <ul className="mt-2 flex flex-wrap gap-2">
                    {picks.map((option) => (
                        <li key={option.id}>
                            <button
                                type="button"
                                onClick={() => toggle(option.id)}
                                className="inline-flex items-center gap-1 rounded-full border border-stone-300 bg-stone-50 px-2 py-0.5 text-stone-700 hover:bg-stone-100 dark:border-stone-700 dark:bg-stone-800 dark:text-stone-200 dark:hover:bg-stone-700"
                            >
                                {option.label}
                                <span aria-hidden="true">×</span>
                                <span className="sr-only">Remove</span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
            {selected.map((id) => (
                <input key={id} type="hidden" name={`${field}[]`} value={id} />
            ))}
            {error && <span className="mt-1 block text-sm text-red-700 dark:text-red-300">{error}</span>}
        </div>
    );
}

function Chevron() {
    return (
        <svg viewBox="0 0 16 16" aria-hidden="true" className="h-4 w-4 shrink-0 text-stone-400 dark:text-stone-500">
            <path
                d="M3.5 6 8 11 12.5 6"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function MemberList({
    rows,
    empty,
}: {
    rows: { id: number; href: string; title: string; label: string; status: string; remove: string }[];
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
                            <p>It leaves this group and stays on Monitors.</p>
                        </ConfirmDelete>
                    </div>
                </li>
            ))}
        </ul>
    );
}
