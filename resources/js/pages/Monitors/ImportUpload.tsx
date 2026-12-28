import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ImportDropzone from '../../components/ImportDropzone';
import { pageLayout } from '../../components/Layout';
import { backLinkClass, leadClass, pageClass, pageHeaderClass, pageTitleClass } from '../../ui';

type Props = {
    kind: 'ip' | 'domain';
    action: string;
    back: string;
    history: string;
};

export default function ImportUpload({ kind, action, back, history }: Props) {
    const noun = kind === 'ip' ? 'IP addresses' : 'domains';
    return (
        <div className={pageClass}>
            <div className="flex flex-col gap-3">
                <p className="flex flex-wrap gap-x-4 gap-y-1 text-base sm:text-sm">
                    <Link href={back} className={backLinkClass}>
                        {kind === 'ip' ? 'IP addresses' : 'Domains'}
                    </Link>
                    <Link href={history} className={backLinkClass}>
                        Import history
                    </Link>
                </p>
                <div className={pageHeaderClass}>
                    <h1 className={pageTitleClass}>Import {noun}</h1>
                    <p className={leadClass}>
                        Upload a CSV. The first column is the {kind === 'ip' ? 'address or range' : 'domain'}. An
                        optional second column is a label.
                    </p>
                </div>
            </div>
            <ImportDropzone action={action} />
        </div>
    );
}

ImportUpload.layout = (page: ReactNode) => pageLayout(page);
