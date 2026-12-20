import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import TimeCell from '../../components/TimeCell';
import { Pager, type Paginator } from './list';

type ImportRecord = {
    id: number;
    kind: string;
    filename: string;
    status: string;
    imported: number;
    skipped: number;
    created_at: string;
};

type Props = {
    imports: Paginator<ImportRecord>;
};

const headClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
const cellClass =
    'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm dark:border-white/5';

export default function ImportHistory({ imports }: Props) {
    return (
        <div className="flex flex-col gap-8">
            <div>
                <h1 className="font-serif text-3xl tracking-tight text-balance">Import history</h1>
                <p className="mt-2 text-base text-stone-600 sm:text-sm dark:text-stone-400">
                    Previous CSV imports for IP addresses and domains.
                </p>
            </div>

            {imports.total === 0 ? (
                <p className="text-base text-stone-500 sm:text-sm dark:text-stone-400">No imports yet.</p>
            ) : (
                <div className="-mx-6 -my-2 overflow-x-auto whitespace-nowrap">
                    <div className="inline-block min-w-full px-6 py-2 align-middle">
                        <table className="w-full text-left">
                            <thead>
                                <tr>
                                    <th className={headClass}>File</th>
                                    <th className={headClass}>Kind</th>
                                    <th className={headClass}>Status</th>
                                    <th className={headClass}>Imported</th>
                                    <th className={headClass}>Skipped</th>
                                    <th className={headClass}>Started</th>
                                </tr>
                            </thead>
                            <tbody>
                                {imports.data.map((record) => (
                                    <tr key={record.id}>
                                        <td className={`${cellClass} font-medium text-stone-900 dark:text-stone-100`}>
                                            <Link
                                                href={showPath(record)}
                                                aria-label={`${record.filename}, ${kindLabel(record.kind)}, ${statusLabel(record.status)}`}
                                                className="hover:underline"
                                            >
                                                {record.filename}
                                            </Link>
                                        </td>
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {kindLabel(record.kind)}
                                        </td>
                                        <td className={`${cellClass} text-stone-600 dark:text-stone-400`}>
                                            {statusLabel(record.status)}
                                        </td>
                                        <td className={`${cellClass} tabular-nums text-stone-600 dark:text-stone-400`}>
                                            {record.imported}
                                        </td>
                                        <td className={`${cellClass} tabular-nums text-stone-600 dark:text-stone-400`}>
                                            {record.skipped}
                                        </td>
                                        <TimeCell
                                            value={record.created_at}
                                            className={`${cellClass} text-stone-600 tabular-nums dark:text-stone-400`}
                                        />
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </div>
            )}
            <Pager page={imports} />
        </div>
    );
}

ImportHistory.layout = (page: ReactNode) => pageLayout(page);

function showPath(record: ImportRecord) {
    return record.kind === 'domain' ? `/monitored-domains/imports/${record.id}` : `/monitored-ips/imports/${record.id}`;
}

function kindLabel(kind: string) {
    return kind === 'domain' ? 'Domains' : 'IP addresses';
}

function statusLabel(status: string) {
    switch (status) {
        case 'draft':
            return 'Draft';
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
