import type { DNSHealth } from './dnsHealthDisplay';

export function beginDomainDnsCheck(
    checkedAt: string | null | undefined,
    setCheckedAtBeforePoll: (value: string | null) => void,
    setDnsCheckPending: (value: boolean) => void,
): void {
    setCheckedAtBeforePoll(checkedAt ?? null);
    setDnsCheckPending(true);
}

export function onDomainCheckFormStart(
    kind: 'domain' | 'ip',
    dnsHealth: DNSHealth | null | undefined,
    setCheckedAtBeforePoll: (value: string | null) => void,
    setDnsCheckPending: (value: boolean) => void,
): void {
    if (kind !== 'domain') {
        return;
    }
    beginDomainDnsCheck(dnsHealth?.checked_at, setCheckedAtBeforePoll, setDnsCheckPending);
}
