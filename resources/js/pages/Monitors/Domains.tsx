import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import {
    AddMonitor,
    ImportBannerNotice,
    ImportButton,
    MonitorList,
    Pager,
    type ImportBanner,
    type Paginator,
} from './list';

type Domain = { id: number; label: string; domain: string; last_status: string };

export default function Domains({
    domains,
    import: latest,
}: {
    domains: Paginator<Domain>;
    import: ImportBanner | null;
}) {
    return (
        <div>
            <div className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="font-serif text-3xl">Domains</h1>
                    <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                        Sending domains checked against the public blocklist catalog.
                    </p>
                </div>
                <ImportButton action="/monitored-domains/import" title="Import domains" />
            </div>
            <ImportBannerNotice
                record={latest}
                href={latest ? `/monitored-domains/imports/${latest.id}` : '/monitored-domains'}
                dismiss={latest ? `/monitored-domains/imports/${latest.id}/dismissal` : '/monitored-domains'}
            />
            <AddMonitor
                action="/monitored-domains"
                submit="Add domain"
                fields={[
                    { label: 'Label', name: 'label' },
                    { label: 'Domain', name: 'domain' },
                ]}
            />
            <MonitorList
                rows={domains.data.map((domain) => ({
                    id: domain.id,
                    href: `/monitored-domains/${domain.id}`,
                    title: domain.domain,
                    label: domain.label,
                    status: domain.last_status,
                    remove: `/monitored-domains/${domain.id}`,
                    kind: 'domain' as const,
                }))}
                empty="No domains yet."
            />
            <Pager page={domains} />
        </div>
    );
}

Domains.layout = (page: ReactNode) => pageLayout(page);
