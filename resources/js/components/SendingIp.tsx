import Status from './Status';
import { Time } from './TimeCell';

export type ReverseDNSPtrLine = { name: string; detail: string };

export type SeedSendingFCrDNSReady = {
    state: 'ready';
    status: string;
    label: string;
    detail: string;
    partial_note?: string;
    partial_summary?: string;
    partial_unchecked_hint?: string;
    partial_checked_names?: string[];
    partial_unchecked_names?: string[];
    partial_footer?: string;
    ptr_caveat?: string;
    ptr_lines?: ReverseDNSPtrLine[];
    truncated?: boolean;
    checked_at?: string;
    retry_hint?: string;
    confirmed?: string;
    names?: string[];
};

export type SeedSendingIPData =
    | { recorded: false }
    | {
          recorded: true;
          address: string;
          family?: 'ipv4' | 'ipv6';
          fcrdns?: { state: 'pending' } | SeedSendingFCrDNSReady;
      };

type Props = { sendingIp: SeedSendingIPData };

export const seedSendingTranslatedSkipDetail = "This address isn't a public sending IP.";

const fcrdnsBadgeLabels: Record<string, string> = {
    forward_confirmed: 'Reverse DNS confirmed',
    missing: 'No reverse DNS (PTR) record',
    mismatch: 'Reverse DNS does not match this IP',
    partial_no_match: 'No match in the first 10 PTR names',
    error: "Couldn't check reverse DNS",
    skipped: 'Not checked: not a public sending IP',
};

function familyBadge(family: 'ipv4' | 'ipv6') {
    const label = family === 'ipv6' ? 'IPv6' : 'IPv4';
    return (
        <span className="rounded bg-stone-200 px-2 py-0.5 text-xs font-medium text-stone-800 dark:bg-stone-700 dark:text-stone-200">
            {label}
        </span>
    );
}

function PartialPTRNamesNote({ fcrdns }: { fcrdns: SeedSendingFCrDNSReady }) {
    const unchecked = fcrdns.partial_unchecked_names ?? [];
    const chipClass =
        'inline-block max-w-full rounded-md bg-stone-100 px-2 py-0.5 font-mono text-sm whitespace-normal [overflow-wrap:anywhere] text-stone-800 dark:bg-white/10 dark:text-stone-100';
    return (
        <div className="mt-2 flex min-w-0 max-w-full flex-col gap-2 text-sm text-stone-600 dark:text-stone-400">
            {fcrdns.partial_summary && <p>{fcrdns.partial_summary}</p>}
            {fcrdns.partial_unchecked_hint && <p>{fcrdns.partial_unchecked_hint}</p>}
            {unchecked.length > 0 && (
                <>
                    <p className="mt-1">We did not check:</p>
                    <ul className="flex min-w-0 flex-wrap gap-1.5">
                        {unchecked.map((name) => (
                            <li key={`u-${name}`} className="min-w-0">
                                <span className={chipClass}>{name}</span>
                            </li>
                        ))}
                    </ul>
                </>
            )}
            {fcrdns.partial_footer && <p>{fcrdns.partial_footer}</p>}
        </div>
    );
}

function PtrNamesList({ lines }: { lines: ReverseDNSPtrLine[] }) {
    return (
        <ul className="mt-3 flex min-w-0 flex-col gap-2 text-sm">
            {lines.map((line) => (
                <li
                    key={line.name}
                    className="min-w-0 rounded-md border border-stone-200 px-3 py-2 dark:border-stone-700"
                >
                    <p className="font-mono text-xs text-stone-500 dark:text-stone-400">PTR name</p>
                    <p className="mt-0.5 font-mono font-medium break-words text-stone-900 dark:text-stone-100">
                        {line.name}
                    </p>
                    <p className="mt-1 break-words text-stone-600 dark:text-stone-400">{line.detail}</p>
                </li>
            ))}
        </ul>
    );
}

export function SendingIpPanel({ sendingIp }: Props) {
    if (!sendingIp.recorded) {
        return null;
    }

    const display = sendingIp.address === 'unknown' ? 'unknown' : sendingIp.address;

    return (
        <section className="mt-6 w-full min-w-0 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">Sending IP</h3>
            <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
                <span className="font-mono font-medium text-stone-900 dark:text-stone-100">{display}</span>
                {sendingIp.family && display !== 'unknown' && familyBadge(sendingIp.family)}
            </div>

            {sendingIp.fcrdns && sendingIp.fcrdns.state === 'pending' && (
                <p className="mt-3 text-sm text-stone-600 dark:text-stone-400">Checking reverse DNS…</p>
            )}

            {sendingIp.fcrdns && sendingIp.fcrdns.state === 'ready' && (
                <div className="mt-4 border-t border-stone-200 pt-4 dark:border-stone-700">
                    <p className="mb-2 text-xs font-medium uppercase tracking-wide text-stone-500 dark:text-stone-400">
                        Reverse DNS
                    </p>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <Status
                            value={sendingIp.fcrdns.status}
                            label={fcrdnsBadgeLabels[sendingIp.fcrdns.status] ?? sendingIp.fcrdns.label}
                        />
                        {sendingIp.fcrdns.checked_at && (
                            <p className="shrink-0 text-xs text-stone-500 dark:text-stone-400">
                                Checked <Time value={sendingIp.fcrdns.checked_at} />
                            </p>
                        )}
                    </div>
                    {sendingIp.fcrdns.detail && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">{sendingIp.fcrdns.detail}</p>
                    )}
                    {sendingIp.fcrdns.partial_summary || (sendingIp.fcrdns.partial_unchecked_names?.length ?? 0) > 0 ? (
                        <PartialPTRNamesNote fcrdns={sendingIp.fcrdns} />
                    ) : (
                        sendingIp.fcrdns.partial_note && (
                            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                                {sendingIp.fcrdns.partial_note}
                            </p>
                        )
                    )}
                    {sendingIp.fcrdns.ptr_caveat && (
                        <p className="mt-2 text-sm text-amber-800 dark:text-amber-200/90">
                            {sendingIp.fcrdns.ptr_caveat}
                        </p>
                    )}
                    {sendingIp.fcrdns.ptr_lines && sendingIp.fcrdns.ptr_lines.length > 0 && (
                        <PtrNamesList lines={sendingIp.fcrdns.ptr_lines} />
                    )}
                    {sendingIp.fcrdns.retry_hint && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">{sendingIp.fcrdns.retry_hint}</p>
                    )}
                </div>
            )}
        </section>
    );
}
