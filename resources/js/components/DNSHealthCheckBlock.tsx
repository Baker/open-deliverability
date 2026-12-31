import type { ReactNode } from 'react';

import { Time } from './TimeCell';
import Status, { dnsHealthBadgeTone } from './Status';

export const dnsUnrecognizedText = "This DNS check result isn't recognized. Choose Check now to update it.";

type Props = {
    title: string;
    status: string;
    badgeLabel: string;
    badgeTone?: string;
    unrecognized?: boolean;
    detail: ReactNode;
    stale?: boolean;
    lastGoodStale?: boolean;
    lastGoodAt?: string | null;
    lastGood?: ReactNode;
    children?: ReactNode;
};

export default function DNSHealthCheckBlock({
    title,
    status,
    badgeLabel,
    badgeTone,
    unrecognized,
    detail,
    stale,
    lastGoodStale,
    lastGoodAt,
    lastGood,
    children,
}: Props) {
    return (
        <div className="flex min-w-0 flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
                <h3 className="text-base font-medium text-stone-900 sm:text-sm dark:text-stone-100">{title}</h3>
                {unrecognized ? (
                    <Status value="unknown" label={dnsUnrecognizedText} />
                ) : (
                    <Status value={badgeTone ?? dnsHealthBadgeTone(status)} label={badgeLabel} />
                )}
                {stale && (
                    <span className="rounded-full bg-amber-100 px-2 py-0.5 text-sm font-medium text-amber-900 dark:bg-amber-950 dark:text-amber-200">
                        Stale
                    </span>
                )}
            </div>
            {detail && (
                <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                    {detail}
                </p>
            )}
            {lastGoodAt && lastGood && (
                <div className="flex min-w-0 flex-col gap-2 rounded-lg border border-stone-950/10 bg-stone-50/80 px-4 py-3 dark:border-white/10 dark:bg-stone-900/40">
                    <div className="flex flex-wrap items-center gap-2">
                        <p className="text-sm text-stone-600 dark:text-stone-400">
                            Last successful check <Time value={lastGoodAt} />
                        </p>
                        {lastGoodStale && (
                            <span className="rounded-full bg-amber-100 px-2 py-0.5 text-sm font-medium text-amber-900 dark:bg-amber-950 dark:text-amber-200">
                                Stale
                            </span>
                        )}
                    </div>
                    {lastGood}
                </div>
            )}
            {children}
        </div>
    );
}
