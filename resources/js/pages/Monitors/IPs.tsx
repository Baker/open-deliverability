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

type IP = { id: number; label: string; address: string; last_status: string };

export default function IPs({ ips, import: latest }: { ips: Paginator<IP>; import: ImportBanner | null }) {
    return (
        <div>
            <div className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="font-serif text-3xl">IP addresses</h1>
                    <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                        Sending IPs checked against the public blocklist catalog.
                    </p>
                </div>
                <ImportButton action="/monitored-ips/import" title="Import IP addresses" />
            </div>
            <ImportBannerNotice
                record={latest}
                href={latest ? `/monitored-ips/imports/${latest.id}` : '/monitored-ips'}
                dismiss={latest ? `/monitored-ips/imports/${latest.id}/dismissal` : '/monitored-ips'}
            />
            <AddMonitor
                action="/monitored-ips"
                submit="Add IP"
                fields={[
                    { label: 'Label', name: 'label' },
                    { label: 'Address', name: 'address' },
                ]}
            />
            <MonitorList
                rows={ips.data.map((ip) => ({
                    id: ip.id,
                    href: `/monitored-ips/${ip.id}`,
                    title: ip.address,
                    label: ip.label,
                    status: ip.last_status,
                    remove: `/monitored-ips/${ip.id}`,
                    kind: 'address' as const,
                }))}
                empty="No IP addresses yet."
            />
            <Pager page={ips} />
        </div>
    );
}

IPs.layout = (page: ReactNode) => pageLayout(page);
