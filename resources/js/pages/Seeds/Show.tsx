import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import Status from '../../components/Status';
import { Time } from '../../components/TimeCell';
import { backLinkClass, bodyTextClass, leadClass, mutedClass, pageClass, pageTitleClass, panelClass } from '../../ui';

type SeedTest = {
    id: number;
    subject: string;
    from_address: string;
    message_id: string;
    status: string;
    received_at: string;
    text_preview: string | null;
    headers: Record<string, string[]> | null;
    authentication_results: Record<string, AuthRow> | null;
};

type AuthRow = { result?: string; valid?: boolean };

type Placement = {
    id: number;
    provider: string;
    address: string;
    status: string;
    folder: string | null;
    headers: Record<string, string[]> | null;
    metadata: {
        internal_date?: string;
        flags?: string[];
        labels?: string[];
        size?: number;
    } | null;
    checked_at: string | null;
};

type Props = { test: SeedTest; placements: Placement[] };

export default function Show({ test, placements }: Props) {
    const auth = test.authentication_results ?? {};

    return (
        <div className={pageClass}>
            <div className="flex flex-col gap-3">
                <Link href="/seed-tests" className={backLinkClass}>
                    Seed tests
                </Link>
                <div className="flex flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-2">
                        <h1 className={pageTitleClass}>{test.subject || '(no subject)'}</h1>
                        <p className={leadClass}>
                            {test.from_address} · <span className="font-mono">{test.message_id}</span>
                        </p>
                    </div>
                    <Status value={test.status} />
                </div>
            </div>

            <article className={`${panelClass} flex flex-col gap-4`}>
                <h2 className="font-medium">Received at the seed MX</h2>
                <dl className={`grid gap-3 ${bodyTextClass} sm:grid-cols-4`}>
                    <Auth label="SPF" value={authValue(auth.spf)} />
                    <Auth label="DKIM" value={authValue(auth.dkim)} />
                    <Auth label="DKIM2" value={authValue(auth.dkim2)} />
                    <Auth label="DMARC" value={authValue(auth.dmarc)} />
                </dl>
                {test.text_preview && (
                    <p className={`${bodyTextClass} whitespace-pre-wrap text-stone-700 dark:text-stone-300`}>
                        {test.text_preview}
                    </p>
                )}
                <Headers headers={test.headers} />
            </article>

            <div className="flex flex-col gap-4">
                {placements.map((placement) => (
                    <article key={placement.id} className={`${panelClass} flex flex-col gap-4`}>
                        <div className="flex items-center justify-between gap-4">
                            <div className="flex flex-col gap-1">
                                <h2 className="font-medium">
                                    {placement.provider} · {placement.address}
                                </h2>
                                <p className={mutedClass}>
                                    {placement.folder ?? 'Not seen yet'}
                                    {placement.metadata?.size ? ` · ${placement.metadata.size} bytes` : ''}
                                    {placement.metadata?.flags?.length
                                        ? ` · ${placement.metadata.flags.join(', ')}`
                                        : ''}
                                    {placement.metadata?.internal_date && (
                                        <>
                                            {' · '}
                                            <Time value={placement.metadata.internal_date} />
                                        </>
                                    )}
                                </p>
                            </div>
                            <Status value={placement.status} />
                        </div>
                        <Headers headers={placement.headers} />
                    </article>
                ))}
            </div>
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);

function authValue(row: AuthRow | undefined) {
    if (!row) return '—';
    if (row.result) return row.result;
    if (typeof row.valid === 'boolean') return row.valid ? 'pass' : 'fail';
    return '—';
}

function Auth({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <dt className="text-stone-500 dark:text-stone-400">{label}</dt>
            <dd className="font-medium">{value}</dd>
        </div>
    );
}

function Headers({ headers }: { headers: Record<string, string[]> | null }) {
    const lines = Object.entries(headers ?? {}).flatMap(([key, values]) => values.map((value) => `${key}: ${value}`));
    if (lines.length === 0) return null;
    return (
        <details>
            <summary className={`cursor-pointer ${bodyTextClass} text-stone-500 dark:text-stone-400`}>Headers</summary>
            <pre className="mt-3 overflow-x-auto rounded-md bg-stone-100 p-3 text-xs leading-relaxed text-stone-800 dark:bg-stone-950 dark:text-stone-200">
                {lines.join('\n')}
            </pre>
        </details>
    );
}
