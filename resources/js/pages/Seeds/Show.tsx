import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { AuthAlignmentPanel, type SeedAuthAlignmentData } from '../../components/AuthAlignment';
import { PlacementSummaryPanel, type PlacementSummaryData } from '../../components/PlacementSummary';
import Status from '../../components/Status';
import { Time } from '../../components/TimeCell';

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

type SeedTestPlacementSummary = {
    overall: PlacementSummaryData;
    by_provider: Record<string, PlacementSummaryData>;
};

type Props = {
    test: SeedTest;
    placements: Placement[];
    placement_summary: SeedTestPlacementSummary;
    auth_alignment: SeedAuthAlignmentData;
};

const providerOrder = ['gmail', 'outlook', 'imap'];

export default function Show({ test, placements, placement_summary, auth_alignment }: Props) {
    const auth = test.authentication_results ?? {};

    return (
        <div>
            <Link
                href="/seed-tests"
                className="text-sm text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
            >
                Seed tests
            </Link>
            <div className="mt-3 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <h1 className="font-serif text-3xl">{test.subject || '(no subject)'}</h1>
                    <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                        {test.from_address} · <span className="font-mono">{test.message_id}</span>
                    </p>
                </div>
                <span className="flex flex-wrap items-center gap-2">
                    {placement_summary.overall.provisional && (
                        <span className="rounded-full bg-sky-100 px-2 py-0.5 text-xs font-medium text-sky-900 dark:bg-sky-950 dark:text-sky-200">
                            Provisional
                        </span>
                    )}
                    <Status value={test.status} />
                </span>
            </div>

            <div className="mt-8 flex flex-col gap-4">
                <PlacementSummaryPanel summary={placement_summary.overall} title="Placement overall" />
                {providerSections(placement_summary.by_provider).map(([provider, summary]) => (
                    <PlacementSummaryPanel key={provider} summary={summary} title={`Placement · ${provider}`} />
                ))}
            </div>

            <article className="mt-8 rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                <h2 className="font-medium">Received at the seed MX</h2>
                <dl className="mt-4 grid gap-3 text-sm sm:grid-cols-4">
                    <Auth label="SPF" value={authValue(auth.spf)} />
                    <Auth label="DKIM" value={authValue(auth.dkim)} />
                    <Auth label="DKIM2" value={authValue(auth.dkim2)} />
                    <Auth label="DMARC" value={authValue(auth.dmarc)} />
                </dl>
                <AuthAlignmentPanel alignment={auth_alignment} />
                {test.text_preview && (
                    <p className="mt-4 text-sm whitespace-pre-wrap text-stone-700 dark:text-stone-300">
                        {test.text_preview}
                    </p>
                )}
                <Headers headers={test.headers} />
            </article>

            <div className="mt-6 grid gap-4">
                {placements.map((placement) => (
                    <article
                        key={placement.id}
                        className="rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5"
                    >
                        <div className="flex items-center justify-between gap-4">
                            <div>
                                <h2 className="font-medium">
                                    {placement.provider} · {placement.address}
                                </h2>
                                <p className="mt-1 text-sm text-stone-500 dark:text-stone-400">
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

function providerSections(byProvider: Record<string, PlacementSummaryData>): [string, PlacementSummaryData][] {
    const keys = Object.keys(byProvider);
    const ordered = providerOrder.filter((provider) => keys.includes(provider));
    const rest = keys.filter((provider) => !providerOrder.includes(provider)).sort();
    return [...ordered, ...rest].map((provider) => [provider, byProvider[provider]]);
}

function Headers({ headers }: { headers: Record<string, string[]> | null }) {
    const lines = Object.entries(headers ?? {}).flatMap(([key, values]) => values.map((value) => `${key}: ${value}`));
    if (lines.length === 0) return null;
    return (
        <details className="mt-4">
            <summary className="cursor-pointer text-sm text-stone-500 dark:text-stone-400">Headers</summary>
            <pre className="mt-3 overflow-x-auto rounded-md bg-stone-50 p-3 text-xs leading-relaxed text-stone-800 dark:text-stone-200 dark:bg-stone-950">
                {lines.join('\n')}
            </pre>
        </details>
    );
}
