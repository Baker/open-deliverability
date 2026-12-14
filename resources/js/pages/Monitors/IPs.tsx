import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { AddMonitor, MonitorList } from './list';

type IP = { id: number; label: string; address: string; last_status: string };

export default function IPs({ ips }: { ips: IP[] }) {
    return (
        <div>
            <h1 className="font-serif text-3xl">IP addresses</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                Sending IPs checked against the public blocklist catalog.
            </p>
            <AddMonitor
                action="/monitored-ips"
                submit="Add IP"
                fields={[
                    { label: 'Label', name: 'label' },
                    { label: 'Address', name: 'address' },
                ]}
            />
            <MonitorList
                rows={ips.map((ip) => ({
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
        </div>
    );
}

IPs.layout = (page: ReactNode) => pageLayout(page);
