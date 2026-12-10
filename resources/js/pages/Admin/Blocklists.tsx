import type { ReactNode } from 'react';

import ConfirmSubmit from '../../components/ConfirmSubmit';
import { pageLayout } from '../../components/Layout';

type List = {
    id: number;
    name: string;
    zone: string;
    kind: string;
    enabled: boolean;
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

export default function Blocklists({ ips, domains, problems }: { ips: List[]; domains: List[]; problems: Problem[] }) {
    return (
        <div>
            <h1 className="font-serif text-3xl">Block lists</h1>
            <p className="mt-2 max-w-2xl text-sm text-stone-600">
                These switches apply to every account. A disabled list is left out of the next check. The last 24 hours
                of lookups are listed under each name.
            </p>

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

function ListGroup({ title, lists }: { title: string; lists: List[] }) {
    const ordered = [...lists].sort(compareLists);
    return (
        <section className="mt-10">
            <h2 className="font-serif text-2xl">{title}</h2>
            <ul className="mt-4 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white">
                {ordered.map((list) => (
                    <li key={list.id} className="flex flex-wrap items-center justify-between gap-4 px-4 py-3">
                        <div>
                            <p className="font-medium">{list.name}</p>
                            <p className={`text-sm ${zoneTone(errorPercent(list))}`}>{list.zone}</p>
                            <p className="mt-1 text-sm text-stone-500">
                                {list.queries === 0
                                    ? 'No lookups in the last 24 hours'
                                    : `${list.queries} lookups · ${list.errors} errors · ${list.average_ms} ms average`}
                            </p>
                        </div>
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
                    </li>
                ))}
            </ul>
        </section>
    );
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
