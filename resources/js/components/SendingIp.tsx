import { Time } from './TimeCell';

export type SeedSendingIPData =
    | { recorded: false }
    | {
          recorded: true;
          address: string;
          family?: 'ipv4' | 'ipv6';
          fcrdns?:
              | { state: 'pending' }
              | {
                    state: 'ready';
                    status: string;
                    label: string;
                    explanation: string;
                    ptr_names?: string[];
                    unchecked_ptr?: number;
                    confirmed_ptr?: string;
                    error_message?: string;
                    retry_hint?: string;
                    checked_at?: string;
                };
      };

type Props = { sendingIp: SeedSendingIPData };

function familyBadge(family: 'ipv4' | 'ipv6') {
    const label = family === 'ipv6' ? 'IPv6' : 'IPv4';
    return (
        <span className="rounded bg-stone-200 px-2 py-0.5 text-xs font-medium text-stone-800 dark:bg-stone-700 dark:text-stone-200">
            {label}
        </span>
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
                    <p className="text-sm font-medium text-stone-800 dark:text-stone-200">{sendingIp.fcrdns.label}</p>
                    {sendingIp.fcrdns.explanation && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                            {sendingIp.fcrdns.explanation}
                        </p>
                    )}
                    {sendingIp.fcrdns.confirmed_ptr && (
                        <p className="mt-2 font-mono text-sm text-stone-800 dark:text-stone-200">
                            {sendingIp.fcrdns.confirmed_ptr}
                        </p>
                    )}
                    {sendingIp.fcrdns.ptr_names && sendingIp.fcrdns.ptr_names.length > 0 && (
                        <ul className="mt-2 space-y-1 font-mono text-sm text-stone-800 dark:text-stone-200">
                            {sendingIp.fcrdns.ptr_names.map((name) => (
                                <li key={name}>{name}</li>
                            ))}
                        </ul>
                    )}
                    {sendingIp.fcrdns.unchecked_ptr != null && sendingIp.fcrdns.unchecked_ptr > 0 && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                            {sendingIp.fcrdns.unchecked_ptr} additional PTR{' '}
                            {sendingIp.fcrdns.unchecked_ptr === 1 ? 'name was' : 'names were'} not checked.
                        </p>
                    )}
                    {sendingIp.fcrdns.error_message && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                            {sendingIp.fcrdns.error_message}
                        </p>
                    )}
                    {sendingIp.fcrdns.retry_hint && (
                        <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">{sendingIp.fcrdns.retry_hint}</p>
                    )}
                    {sendingIp.fcrdns.checked_at && (
                        <p className="mt-3 text-xs text-stone-500 dark:text-stone-500">
                            Checked <Time value={sendingIp.fcrdns.checked_at} />
                        </p>
                    )}
                </div>
            )}
        </section>
    );
}
