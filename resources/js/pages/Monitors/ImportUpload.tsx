import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ImportDropzone from '../../components/ImportDropzone';
import { pageLayout } from '../../components/Layout';

type Props = {
    kind: 'ip' | 'domain';
    action: string;
    back: string;
    history: string;
};

export default function ImportUpload({ kind, action, back, history }: Props) {
    const noun = kind === 'ip' ? 'IP addresses' : 'domains';
    return (
        <div>
            <p className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
                <Link
                    href={back}
                    className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                >
                    {kind === 'ip' ? 'IP addresses' : 'Domains'}
                </Link>
                <Link
                    href={history}
                    className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                >
                    Import history
                </Link>
            </p>
            <h1 className="mt-3 font-serif text-3xl">Import {noun}</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                Upload a CSV. The first column is the {kind === 'ip' ? 'address or range' : 'domain'}. An optional
                second column is a label.
            </p>
            <ImportDropzone action={action} />
        </div>
    );
}

ImportUpload.layout = (page: ReactNode) => pageLayout(page);
