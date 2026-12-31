import DNSHealthCheckBlock, { dnsUnrecognizedText } from '../../components/DNSHealthCheckBlock';
import { dnsHealthBadgeTone } from '../../components/Status';

export type DNSHealthMXHost = { host: string; priority: number };

export type DNSHealthMXFallbackFamily = {
    state: 'present' | 'absent' | 'unchecked';
    addrs?: string[];
};

export type DNSHealthMXFallback = {
    a: DNSHealthMXFallbackFamily;
    aaaa: DNSHealthMXFallbackFamily;
};

export type DNSHealthMXSnap = {
    status: string;
    reason?: string;
    records?: DNSHealthMXHost[];
    fallback?: DNSHealthMXFallback;
};

export type DNSHealthMX = DNSHealthMXSnap & {
    last_good?: DNSHealthMXSnap;
    last_good_at?: string;
};

export type DNSHealthSPFNode = {
    domain: string;
    record?: string;
    term?: string;
    included_from?: string;
    lookup_contribution?: number;
    cumulative_lookups?: number;
    exceeds_lookup_limit?: boolean;
    void?: boolean;
    macro_unevaluated?: boolean;
    error?: string;
    children?: DNSHealthSPFNode[];
};

export type DNSHealthSPFSnap = {
    status: string;
    reason?: string;
    record?: string;
    records?: string[];
    chain?: DNSHealthSPFNode;
    lookup_count?: number;
    void_count?: number;
    warnings?: string[];
};

export type DNSHealthSPF = DNSHealthSPFSnap & {
    last_good?: DNSHealthSPFSnap;
    last_good_at?: string;
};

export type DNSHealthDMARCParsed = {
    p: string;
    p_implicit?: boolean;
    sp?: string;
    sp_default?: boolean;
    pct: number;
    pct_default?: boolean;
    rua?: string[];
    adkim: string;
    adkim_default?: boolean;
    aspf: string;
    aspf_default?: boolean;
    effective_p?: string;
    effective_from?: string;
    applies_to_subdomain?: boolean;
};

export type DNSHealthDMARCSnap = {
    status: string;
    reason?: string;
    lookup_host?: string;
    lookup_source?: string;
    record?: string;
    records?: string[];
    record_count?: number;
    parsed?: DNSHealthDMARCParsed;
    warnings?: string[];
};

export type DNSHealthDMARC = DNSHealthDMARCSnap & {
    last_good?: DNSHealthDMARCSnap;
    last_good_at?: string;
};

export type DNSHealth = {
    checked_at: string;
    stale?: boolean;
    checks: {
        mx: DNSHealthMX;
        spf: DNSHealthSPF;
        dmarc?: DNSHealthDMARC;
    };
};

const mxAddRecordsHint = ' Add MX records for your mail provider, or a null MX if this domain should not receive mail.';

const mxFallbackUnknownText =
    "No MX records. We couldn't check whether this domain has an A or AAAA record, so we can't tell if senders can deliver mail. We'll retry on the next check.";

const mxInvalidMixedNullMXText = 'A null MX record is mixed with regular MX records.';
const mxInvalidNullMXCause = 'A null MX must use priority 0 and be the only MX record.';
const mxInvalidNullMXFix =
    'Remove the null MX to receive mail through your regular mail servers, or keep only the null MX with priority 0 if this domain accepts no mail.';

const mxStatusBadgeLabels: Record<string, string> = {
    ok: 'Mail servers found',
    none: 'No MX records',
    null_mx: "Doesn't accept mail",
    error: "Couldn't check",
};

const spfStatusBadgeLabels: Record<string, string> = {
    ok: 'SPF record found',
    none: 'No SPF record',
    unchecked: 'Not checked yet',
    permerror: 'SPF record problem',
    error: "Couldn't check",
};

const spfPermReasonLabels: Record<string, string> = {
    multiple_spf: 'More than one SPF record',
    syntax: 'SPF syntax error',
    too_many_lookups: 'Too many DNS lookups',
    too_many_void_lookups: 'Too many void DNS lookups',
    too_many_mx_names: 'Too many MX hostnames',
    include_loop: 'SPF include loop',
    redirect_loop: 'SPF redirect loop',
    include_no_spf: 'Included domain has no SPF',
};

const dnsHealthStaleMs = 90 * 60 * 1000;

export function dnsHealthLastGoodStale(lastGoodAt?: string | null): boolean {
    if (!lastGoodAt) {
        return false;
    }
    const t = new Date(lastGoodAt).getTime();
    if (Number.isNaN(t)) {
        return false;
    }
    return Date.now() - t > dnsHealthStaleMs;
}

function fallbackPresent(
    family: DNSHealthMXFallbackFamily | undefined,
): family is DNSHealthMXFallbackFamily & { addrs: string[] } {
    return family?.state === 'present' && !!family.addrs?.length;
}

function mxNodataExplanation(mx: DNSHealthMX): string {
    const fb = mx.fallback;
    if (!fb) {
        return dnsUnrecognizedText;
    }
    const aPresent = fallbackPresent(fb.a);
    const aaaaPresent = fallbackPresent(fb.aaaa);
    const aAbsent = fb.a.state === 'absent';
    const aaaaAbsent = fb.aaaa.state === 'absent';
    const aUnchecked = fb.a.state === 'unchecked';
    const aaaaUnchecked = fb.aaaa.state === 'unchecked';

    if (aAbsent && aaaaAbsent) {
        return `No MX records and there's no A or AAAA record either, so mail can't be delivered.${mxAddRecordsHint}`;
    }
    if (aUnchecked && aaaaUnchecked) {
        return mxFallbackUnknownText;
    }
    if ((aUnchecked && aaaaAbsent && !aaaaPresent) || (aaaaUnchecked && aAbsent && !aPresent)) {
        return mxFallbackUnknownText;
    }
    if (aPresent && aaaaUnchecked) {
        const addrs = fb.a.addrs!.join(', ');
        return `No MX records. Mail may fall back to this domain's A record (${addrs}). We couldn't check whether this domain has an AAAA record.${mxAddRecordsHint}`;
    }
    if (aaaaPresent && aUnchecked) {
        const addrs = fb.aaaa.addrs!.join(', ');
        return `No MX records. Mail may fall back to this domain's AAAA record (${addrs}). We couldn't check whether this domain has an A record.${mxAddRecordsHint}`;
    }
    if (aPresent && aaaaPresent) {
        return `No MX records. Mail may fall back to this domain's A record (${fb.a.addrs!.join(', ')}) and AAAA record (${fb.aaaa.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    if (aPresent && aaaaAbsent) {
        return `No MX records. Mail falls back to this domain's A record (${fb.a.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    if (aaaaPresent && aAbsent) {
        return `No MX records. Mail falls back to this domain's AAAA record (${fb.aaaa.addrs!.join(', ')}).${mxAddRecordsHint}`;
    }
    return mxFallbackUnknownText;
}

export function mxBadgeLabel(mx: DNSHealthMX): string {
    if (mx.status === 'error' && (mx.reason === 'mixed_null_mx' || mx.reason === 'invalid_null_mx')) {
        return 'Invalid MX records';
    }
    return mxStatusBadgeLabels[mx.status] ?? mx.status;
}

export function mxUnrecognized(mx: DNSHealthMX): boolean {
    if (mx.status === 'error' && mx.reason) {
        return false;
    }
    return !mxStatusBadgeLabels[mx.status];
}

export function mxExplanation(mx: DNSHealthMX): string | null {
    if (mx.status === 'ok') {
        return 'Mail to this domain goes to the lowest priority number first.';
    }
    if (mx.status === 'null_mx') {
        return "This domain says it accepts no mail. If that's intentional, nothing to do. If you send from it or expect replies or bounces, replace it with your provider's MX records.";
    }
    if (mx.status === 'none' && mx.reason === 'nxdomain') {
        return "This domain doesn't exist in DNS. Check the spelling and registration.";
    }
    if (mx.status === 'none' && mx.reason === 'nodata') {
        return mxNodataExplanation(mx);
    }
    if (mx.status === 'error') {
        if (mx.reason === 'mixed_null_mx') {
            return `${mxInvalidMixedNullMXText} ${mxInvalidNullMXFix}`;
        }
        if (mx.reason === 'invalid_null_mx') {
            return `${mxInvalidNullMXCause} ${mxInvalidNullMXFix}`;
        }
        return "Couldn't check MX records (DNS lookup failed or timed out). We'll retry on the next check.";
    }
    if (!mxStatusBadgeLabels[mx.status]) {
        return null;
    }
    return null;
}

export function spfBadgeLabel(spf: DNSHealthSPF): string {
    if (spf.status === 'permerror' && spf.reason && spfPermReasonLabels[spf.reason]) {
        return spfPermReasonLabels[spf.reason];
    }
    if (spf.status === 'ok' && spf.warnings?.includes('plus_all')) {
        return 'Allows any sender (+all)';
    }
    if (spf.status === 'ok' && spf.warnings?.includes('question_all')) {
        return 'Permissive ?all';
    }
    return spfStatusBadgeLabels[spf.status] ?? spf.status;
}

export function spfUnrecognized(spf: DNSHealthSPF): boolean {
    if (spf.status === 'permerror' && spf.reason) {
        return !spfPermReasonLabels[spf.reason];
    }
    if (spf.status === 'ok' && (spf.warnings?.includes('plus_all') || spf.warnings?.includes('question_all'))) {
        return false;
    }
    return !spfStatusBadgeLabels[spf.status];
}

function spfWarningCopy(warnings: string[] | undefined): string[] {
    if (!warnings?.length) return [];
    const lines: string[] = [];
    if (warnings.includes('plus_all')) {
        lines.push(
            '+all lets any server send mail as this domain. Change it to -all or ~all so only the hosts you list may send.',
        );
    }
    if (warnings.includes('question_all')) {
        lines.push(
            '?all is unusually permissive. Use ~all or -all if you want receivers to treat unknown senders as suspicious.',
        );
    }
    if (warnings.includes('no_all')) {
        lines.push('There is no all or redirect, so receivers treat unknown senders as neutral.');
    }
    if (warnings.includes('redirect_ignored')) {
        lines.push('This record has both an all mechanism and a redirect; receivers ignore the redirect.');
    }
    return lines;
}

function countMacroNodes(node?: DNSHealthSPFNode): number {
    if (!node) {
        return 0;
    }
    let total = node.macro_unevaluated ? 1 : 0;
    for (const child of node.children ?? []) {
        total += countMacroNodes(child);
    }
    return total;
}

function spfLookupSummary(spf: DNSHealthSPFSnap): string | null {
    const n = spf.lookup_count;
    const macroSkipped = countMacroNodes(spf.chain);
    const macroNote =
        macroSkipped > 0 ? ` (${macroSkipped} macro term${macroSkipped === 1 ? '' : 's'} not counted)` : '';
    if (n == null || n === 0) {
        return macroSkipped > 0
            ? `${macroSkipped} macro term${macroSkipped === 1 ? '' : 's'} not counted in lookup limits.`
            : null;
    }
    if (spf.status === 'permerror' && spf.reason === 'too_many_void_lookups') {
        const v = spf.void_count ?? 0;
        if (v > 0) {
            return `${v} void DNS lookup${v === 1 ? '' : 's'} (limit 2).`;
        }
        return null;
    }
    if (spf.status === 'permerror' && spf.reason === 'too_many_lookups') {
        return `This record needs ${n} DNS lookups. SPF allows at most 10, so receivers may reject it.${macroNote}`;
    }
    if (spf.status === 'ok' && (spf.void_count ?? 0) > 0) {
        const v = spf.void_count ?? 0;
        return `This record uses ${n} of 10 allowed DNS lookups. ${v} void lookup${v === 1 ? '' : 's'} (limit 2).`;
    }
    if (spf.status === 'ok') {
        return `This record uses ${n} of 10 allowed DNS lookups${macroNote}.`;
    }
    return null;
}

function spfSyntaxHint(record: string | undefined): string {
    if (!record) {
        return 'Fix unknown mechanisms, modifiers, or malformed parts in the SPF record.';
    }
    const parts = record.split(/\s+/).filter((p) => p && !/^v=spf1$/i.test(p));
    for (const part of parts) {
        if (/^(?:[+\-~?])?all(?::|$)/i.test(part)) {
            continue;
        }
        if (/^(?:[+\-~?])?(ip4|ip6|a|mx|ptr|exists|include)(?::|$)/i.test(part)) {
            continue;
        }
        if (/^(?:redirect|exp)=/i.test(part)) {
            continue;
        }
        const token =
            part
                .replace(/^[+\-~?]/, '')
                .split(':')[0]
                ?.split('/')[0] ?? part;
        if (token.length > 0 && token.length < 40 && /^[a-z0-9._%-]+$/i.test(token)) {
            return `This record uses an unknown or malformed term (${token}). Remove it or fix the spelling.`;
        }
    }
    return 'Fix unknown mechanisms, modifiers, or malformed parts in the SPF record.';
}

export function spfExplanation(spf: DNSHealthSPF): string | null {
    const lookupLine = spfLookupSummary(spf);
    const warns = spfWarningCopy(spf.warnings);
    const join = (parts: (string | null | undefined)[]) => parts.filter(Boolean).join(' ');

    if (spf.status === 'unchecked') {
        return 'The first check runs within 30 minutes, or choose Check now.';
    }
    if (spf.status === 'none') {
        return 'Publish a TXT record starting with v=spf1 so receivers know which servers may send for this domain.';
    }
    if (spf.status === 'permerror') {
        switch (spf.reason) {
            case 'multiple_spf':
                return 'This domain has more than one SPF TXT record. Receivers treat that as an error. Merge them into one v=spf1 record.';
            case 'syntax':
                return spfSyntaxHint(spf.record);
            case 'too_many_lookups':
                return join([
                    lookupLine,
                    'Remove includes you no longer use, or ask your email providers for a flatter SPF include.',
                ]);
            case 'too_many_void_lookups':
                return join([
                    lookupLine,
                    'Several DNS lookups in this chain came back empty (void lookups). Fix or remove broken includes and mechanisms that point at missing names.',
                ]);
            case 'too_many_mx_names':
                return 'An mx mechanism may name at most 10 mail hosts. Reduce MX records or split sending across subdomains.';
            case 'include_no_spf':
                return spfIncludeNoSpfCopy(spf.chain);
            case 'include_loop':
                return spfIncludeLoopCopy(spf.chain);
            case 'redirect_loop':
                return spfRedirectLoopCopy(spf.chain);
            default:
                return lookupLine;
        }
    }
    if (spf.status === 'error') {
        return "Couldn't check SPF. DNS lookup failed. We'll retry on the next check, or choose Check now.";
    }
    if (spf.status === 'ok') {
        return join([lookupLine ?? 'SPF tells receivers which hosts may send mail for this domain.', ...warns]);
    }
    if (!spfStatusBadgeLabels[spf.status]) {
        return null;
    }
    return warns.length ? warns.join(' ') : lookupLine;
}

function spfIncludeNoSpfCopy(chain?: DNSHealthSPFNode): string | null {
    const hop = findSpfChainHop(chain, 'include_no_spf');
    if (!hop) {
        return 'An included domain has no SPF record, so receivers treat this SPF record as broken.';
    }
    const from = hop.included_from ? ` (included from ${hop.included_from})` : '';
    return `${hop.domain}${from} has no SPF record, so receivers treat this SPF record as broken. Fix or remove that include.`;
}

function spfIncludeLoopCopy(chain?: DNSHealthSPFNode): string | null {
    const hop = findSpfChainHop(chain, 'include_loop');
    if (!hop) {
        return 'This include chain loops. Remove the include that points back.';
    }
    if (hop.included_from) {
        return `${hop.included_from} includes ${hop.domain}, which points back in a loop. Remove that include.`;
    }
    return `${hop.domain} points back in an include loop. Remove the include that creates the cycle.`;
}

function spfRedirectLoopCopy(chain?: DNSHealthSPFNode): string | null {
    const hop = findSpfChainHop(chain, 'redirect_loop');
    if (!hop) {
        return 'This SPF redirect chain loops. Change or remove the redirect= that points back.';
    }
    if (hop.included_from) {
        return `SPF redirect loop: ${hop.included_from} redirects back to ${hop.domain}. Change or remove the redirect= on ${hop.included_from}.`;
    }
    return `SPF redirect loop: ${hop.domain} points back. Change or remove the redirect= that creates the cycle.`;
}

function findSpfChainHop(node: DNSHealthSPFNode | undefined, error: string): DNSHealthSPFNode | null {
    if (!node) {
        return null;
    }
    if (node.error === error) {
        return node;
    }
    for (const child of node.children ?? []) {
        const hit = findSpfChainHop(child, error);
        if (hit) {
            return hit;
        }
    }
    return null;
}

export function spfBadgeTone(spf: DNSHealthSPF): string {
    if (spf.status === 'permerror') {
        return 'permerror';
    }
    if (spf.status === 'ok' && (spf.warnings?.includes('plus_all') || spf.warnings?.includes('question_all'))) {
        return 'warning';
    }
    return dnsHealthBadgeTone(spf.status);
}

function SpfRecordBlock({ record }: { record: string }) {
    return (
        <div className="max-w-full rounded-md border border-stone-950/10 bg-stone-50/80 px-3 py-2 dark:border-white/10 dark:bg-stone-900/40">
            <p className="m-0 min-w-0 font-mono text-sm break-words whitespace-normal text-stone-800 dark:text-stone-200">
                {record}
            </p>
        </div>
    );
}

function spfLookupHopLabel(node: DNSHealthSPFNode): string | null {
    if (node.macro_unevaluated) {
        return 'Not evaluated without a sender IP';
    }
    if (node.void) {
        return 'Void lookup';
    }
    const direct = node.lookup_contribution;
    const total = node.cumulative_lookups;
    if (direct == null || direct <= 0) {
        if (total != null && total > 0) {
            return `total ${total} lookups`;
        }
        return null;
    }
    if (total != null && total > 0) {
        const unit = direct === 1 ? 'lookup' : 'lookups';
        const over = node.exceeds_lookup_limit ? ', over the limit' : '';
        return `${direct} ${unit} (total ${total})${over}`;
    }
    return `${direct} lookup${direct === 1 ? '' : 's'} here`;
}

function SpfChainNode({
    node,
    depth = 0,
    showRecord = true,
}: {
    node: DNSHealthSPFNode;
    depth?: number;
    showRecord?: boolean;
}) {
    const mobileDepth = Math.min(depth, 3);
    const desktopDepth = Math.min(depth, 6);
    const mobilePadClass = ['', 'pl-0.5', 'pl-1', 'pl-1.5'][mobileDepth] ?? 'pl-1.5';
    const desktopPadClass =
        ['', 'sm:pl-3', 'sm:pl-[1.125rem]', 'sm:pl-[1.875rem]', 'sm:pl-9', 'sm:pl-[3.375rem]', 'sm:pl-[4.5rem]'][
            desktopDepth
        ] ?? 'sm:pl-[4.5rem]';
    const hopLabel = spfLookupHopLabel(node);
    const limitClass = node.exceeds_lookup_limit
        ? 'font-medium text-amber-800 dark:text-amber-200'
        : 'text-stone-500 dark:text-stone-400';
    return (
        <li className={`min-w-0 list-none ${depth > 0 ? `${mobilePadClass} ${desktopPadClass}` : ''}`}>
            <p className="text-sm font-medium text-stone-800 dark:text-stone-100">{node.domain}</p>
            {showRecord && node.record && <SpfRecordBlock record={node.record} />}
            {hopLabel && <p className={`text-sm ${limitClass}`}>{hopLabel}</p>}
            {node.error === 'include_no_spf' && node.included_from && (
                <p className="text-sm text-amber-800 dark:text-amber-200">
                    {node.domain} (included from {node.included_from}) has no SPF record.
                </p>
            )}
            {node.error === 'include_loop' && node.included_from && (
                <p className="text-sm text-amber-800 dark:text-amber-200">
                    {node.included_from} includes {node.domain}, which points back in a loop.
                </p>
            )}
            {node.error === 'redirect_loop' && node.included_from && (
                <p className="text-sm text-amber-800 dark:text-amber-200">
                    SPF redirect loop: {node.included_from} redirects back to {node.domain}.
                </p>
            )}
            {node.error &&
                node.error !== 'include_no_spf' &&
                node.error !== 'include_loop' &&
                node.error !== 'redirect_loop' && (
                    <p className="text-sm text-red-700 dark:text-red-300">Problem at this hop in the include chain.</p>
                )}
            {node.children && node.children.length > 0 && (
                <ul className="mt-2 flex min-w-0 flex-col gap-3 border-l border-stone-200 pl-3 dark:border-stone-700">
                    {node.children.map((child) => (
                        <SpfChainNode
                            key={`${child.domain}-${child.record ?? ''}`}
                            node={child}
                            depth={depth + 1}
                            showRecord
                        />
                    ))}
                </ul>
            )}
        </li>
    );
}

export function SpfChain({ chain }: { chain: DNSHealthSPFNode }) {
    return (
        <ul className="flex min-w-0 flex-col gap-3">
            <SpfChainNode node={chain} showRecord />
        </ul>
    );
}

function spfChainHasChildHops(chain: DNSHealthSPFNode): boolean {
    return (chain.children?.length ?? 0) > 0;
}

function spfChainHowItWorks(): string {
    return 'Each step shows its own lookups and the running total.';
}

export function SpfDetailBody({ spf }: { spf: DNSHealthSPFSnap }) {
    if (spf.chain) {
        const showHowItWorks = spfChainHasChildHops(spf.chain);
        return (
            <div className="flex min-w-0 flex-col gap-3">
                {showHowItWorks && (
                    <p className="max-w-[56ch] text-sm/6 text-pretty text-stone-600 dark:text-stone-400">
                        {spfChainHowItWorks()}
                    </p>
                )}
                <SpfChain chain={spf.chain} />
            </div>
        );
    }
    const records = spf.records && spf.records.length > 0 ? spf.records : spf.record ? [spf.record] : [];
    if (records.length === 0) {
        return null;
    }
    if (records.length === 1) {
        return (
            <div>
                <p className="text-sm text-stone-500 dark:text-stone-400">Record</p>
                <SpfRecordBlock record={records[0]} />
            </div>
        );
    }
    return (
        <div className="flex flex-col gap-3">
            <p className="text-sm text-stone-500 dark:text-stone-400">Records</p>
            {records.map((record) => (
                <SpfRecordBlock key={record} record={record} />
            ))}
        </div>
    );
}

export function MxRecordsTable({ records }: { records: DNSHealthMXHost[] }) {
    const mxHeadClass =
        'border-b border-stone-950/10 py-3 pr-4 text-base font-medium text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';
    const mxHostCell =
        'min-w-0 border-b border-stone-950/5 py-3 pr-4 text-base font-medium break-all whitespace-normal text-stone-900 last:pr-0 sm:text-sm dark:border-white/5 dark:text-stone-100';
    const mxPriorityCell =
        'w-20 border-b border-stone-950/5 py-3 pr-0 text-right text-base whitespace-nowrap text-stone-600 tabular-nums sm:text-sm dark:border-white/5 dark:text-stone-400';

    return (
        <>
            <ul className="flex min-w-0 flex-col gap-3 sm:hidden">
                {records.map((row) => (
                    <li
                        key={`${row.priority}-${row.host}`}
                        className="min-w-0 rounded-lg border border-stone-950/10 px-4 py-3 dark:border-white/10"
                    >
                        <p className="text-sm text-stone-500 dark:text-stone-400">Host</p>
                        <p className="mt-0.5 min-w-0 font-medium break-all text-stone-900 dark:text-stone-100">
                            {row.host}
                        </p>
                        <p className="mt-3 text-sm text-stone-500 dark:text-stone-400">Priority</p>
                        <p className="mt-0.5 tabular-nums text-stone-900 dark:text-stone-100">{row.priority}</p>
                    </li>
                ))}
            </ul>
            <div className="hidden min-w-0 sm:block">
                <table className="w-full table-fixed text-left">
                    <colgroup>
                        <col />
                        <col className="w-24" />
                    </colgroup>
                    <thead>
                        <tr>
                            <th className={mxHeadClass}>Host</th>
                            <th className={`${mxHeadClass} text-right`}>Priority</th>
                        </tr>
                    </thead>
                    <tbody>
                        {records.map((row) => (
                            <tr key={`${row.priority}-${row.host}`}>
                                <td className={mxHostCell}>{row.host}</td>
                                <td className={mxPriorityCell}>{row.priority}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

export function mxBadgeTone(mx: DNSHealthMX): string {
    if (mx.status === 'error' && (mx.reason === 'mixed_null_mx' || mx.reason === 'invalid_null_mx')) {
        return 'permerror';
    }
    return dnsHealthBadgeTone(mx.status);
}

export function MxCheckBlock({ mx, stale }: { mx: DNSHealthMX; stale?: boolean }) {
    const snapshot = mx.status === 'error' && mx.last_good ? mx.last_good : mx;
    return (
        <DNSHealthCheckBlock
            title="Mail servers (MX)"
            status={mx.status}
            badgeLabel={mxBadgeLabel(mx)}
            badgeTone={mxBadgeTone(mx)}
            unrecognized={mxUnrecognized(mx)}
            detail={mxExplanation(mx)}
            stale={stale}
            lastGoodAt={mx.status === 'error' && mx.last_good ? mx.last_good_at : undefined}
            lastGood={
                mx.status === 'error' && mx.last_good ? (
                    <MxRecordsTable records={mx.last_good.records ?? []} />
                ) : undefined
            }
        >
            {snapshot.status === 'ok' && snapshot.records && snapshot.records.length > 0 && (
                <MxRecordsTable records={snapshot.records} />
            )}
        </DNSHealthCheckBlock>
    );
}

export function SpfCheckBlock({ spf, stale }: { spf: DNSHealthSPF; stale?: boolean }) {
    const showCurrentDetail = spf.status !== 'error';
    const snapshot = showCurrentDetail ? spf : null;
    const lastGoodStale = spf.status === 'error' && spf.last_good_at ? dnsHealthLastGoodStale(spf.last_good_at) : false;
    return (
        <DNSHealthCheckBlock
            title="Sender policy (SPF)"
            status={spf.status}
            badgeLabel={spfBadgeLabel(spf)}
            badgeTone={spfBadgeTone(spf)}
            unrecognized={spfUnrecognized(spf)}
            detail={spfExplanation(spf)}
            stale={stale}
            lastGoodStale={lastGoodStale}
            lastGoodAt={spf.status === 'error' && spf.last_good ? spf.last_good_at : undefined}
            lastGood={spf.status === 'error' && spf.last_good ? <SpfDetailBody spf={spf.last_good} /> : undefined}
        >
            {snapshot && (snapshot.record || snapshot.chain || (snapshot.records?.length ?? 0) > 0) && (
                <SpfDetailBody spf={snapshot} />
            )}
        </DNSHealthCheckBlock>
    );
}

const dmarcStatusBadgeLabels: Record<string, string> = {
    unchecked: 'Not checked yet',
    ok: 'DMARC enforced',
    none: 'Monitor only (p=none)',
    subdomain_not_enforced: 'Not enforced for this subdomain',
    missing: 'No DMARC record',
    multiple: 'More than one DMARC record',
    invalid: 'DMARC record problem',
    error: "Couldn't check",
};

const dmarcInvalidReasonLabels: Record<string, string> = {
    syntax: 'DMARC syntax error',
    malformed: 'DMARC syntax error',
    missing_p: 'Missing policy (p=)',
    bad_policy: 'Invalid policy',
    bad_pct: 'Invalid pct value',
    bad_alignment: 'Invalid alignment mode',
    bad_failure_opt: 'Invalid failure option',
    bad_report_format: 'Invalid report format',
    bad_interval: 'Invalid report interval',
    duplicate_p: 'The p tag appears more than once.',
    duplicate_tag: 'A DMARC tag appears more than once.',
};

const dmarcErrorReasonLabels: Record<string, string> = {
    timeout: 'DNS lookup timed out',
    dns_failure: 'DNS lookup failed',
};

function dmarcAlignmentDisplay(mode: string, isDefault?: boolean): string {
    const base = mode === 's' ? 'strict' : 'relaxed';
    return isDefault ? `${base} (default)` : base;
}

function dmarcEffectivePolicy(parsed: DNSHealthDMARCParsed): string {
    return parsed.effective_p ?? parsed.p;
}

function dmarcPolicyLabel(p: string): string {
    switch (p) {
        case 'reject':
            return 'reject (block spoofed mail)';
        case 'quarantine':
            return 'quarantine (send spoofed mail to spam)';
        case 'none':
            return 'none (monitor only)';
        default:
            return p;
    }
}

function dmarcOrganizationalPolicyLabel(p: string): string {
    switch (p) {
        case 'reject':
            return 'reject (organizational domain)';
        case 'quarantine':
            return 'quarantine (organizational domain)';
        case 'none':
            return 'none (organizational domain)';
        default:
            return `${p} (organizational domain)`;
    }
}

export function dmarcPolicyRowLabel(parsed: DNSHealthDMARCParsed): string {
    if (parsed.applies_to_subdomain) {
        return dmarcOrganizationalPolicyLabel(parsed.p);
    }
    return dmarcPolicyLabel(parsed.p);
}

export function dmarcSubdomainPolicyRow(parsed: DNSHealthDMARCParsed): string {
    const effectiveFromSp = parsed.effective_from === 'sp';
    const inheritsP = parsed.sp_default && parsed.effective_from === 'p';
    const spApplies = Boolean(parsed.applies_to_subdomain && (effectiveFromSp || inheritsP));
    const base = parsed.sp_default ? `not set (subdomains use p=${parsed.p})` : dmarcPolicyLabel(parsed.sp ?? '');
    return spApplies ? `${base}, applies to this subdomain` : base;
}

function dmarcEnforcementSummary(p: string): string | null {
    switch (p) {
        case 'reject':
            return 'Receivers reject mail that fails DMARC.';
        case 'quarantine':
            return 'Receivers send mail that fails DMARC to spam.';
        default:
            return null;
    }
}

export function dmarcLookupNote(dmarc: DNSHealthDMARCSnap): string | null {
    if (dmarc.lookup_source === 'organizational' && dmarc.lookup_host) {
        return `Using the DMARC record from ${dmarc.lookup_host} (organizational domain).`;
    }
    return null;
}

function dmarcRuaCopy(parsed: DNSHealthDMARCParsed | undefined): string | null {
    if (!parsed) {
        return null;
    }
    if (parsed.rua && parsed.rua.length > 0) {
        return `Aggregate reports: ${parsed.rua.join(', ')}`;
    }
    return 'No aggregate report address is set. Add rua=mailto:your-reports@example.com to receive DMARC summaries.';
}

function dmarcWarningCopy(warnings: string[] | undefined): string[] {
    if (!warnings?.length) {
        return [];
    }
    const out: string[] = [];
    for (const w of warnings) {
        if (w === 'partial_pct') {
            out.push('pct is below 100, so the policy applies only to a fraction of mail.');
        } else if (w === 'weak_subdomain_policy') {
            out.push('The subdomain policy (sp) is weaker than the organizational policy (p).');
        }
    }
    return out;
}

export function dmarcBadgeLabel(dmarc: DNSHealthDMARC): string {
    if (dmarc.status === 'invalid' && dmarc.reason && dmarcInvalidReasonLabels[dmarc.reason]) {
        return dmarcInvalidReasonLabels[dmarc.reason];
    }
    if (dmarc.status === 'error' && dmarc.reason && dmarcErrorReasonLabels[dmarc.reason]) {
        return dmarcStatusBadgeLabels.error;
    }
    return dmarcStatusBadgeLabels[dmarc.status] ?? dmarc.status;
}

export function dmarcUnrecognized(dmarc: DNSHealthDMARC): boolean {
    if (dmarc.status === 'invalid') {
        return Boolean(dmarc.reason && !dmarcInvalidReasonLabels[dmarc.reason]);
    }
    if (dmarc.status === 'error') {
        return Boolean(dmarc.reason && !dmarcErrorReasonLabels[dmarc.reason]);
    }
    return !dmarcStatusBadgeLabels[dmarc.status];
}

export function dmarcBadgeTone(dmarc: DNSHealthDMARC): string {
    if (dmarc.status === 'unchecked') {
        return 'pending';
    }
    if (dmarc.status === 'invalid' || dmarc.status === 'multiple') {
        return 'permerror';
    }
    if (dmarc.status === 'none' || dmarc.status === 'missing' || dmarc.status === 'subdomain_not_enforced') {
        return 'warning';
    }
    if (dmarc.status === 'ok' && dmarc.warnings && dmarc.warnings.length > 0) {
        return 'warning';
    }
    if (dmarc.status === 'error') {
        return 'error';
    }
    return dnsHealthBadgeTone(dmarc.status);
}

function dmarcInvalidFix(reason: string | undefined): string {
    switch (reason) {
        case 'missing_p':
            return 'Add a policy tag such as p=none, p=quarantine, or p=reject.';
        case 'bad_policy':
        case 'bad_pct':
        case 'bad_alignment':
            return 'Fix the tagged values so they match the DMARC specification (RFC 7489).';
        case 'malformed':
            return 'Use semicolons between tags and name=value pairs, starting with v=DMARC1.';
        case 'duplicate_p':
            return 'Publish only one p= tag in the DMARC record.';
        case 'duplicate_tag':
            return 'Each DMARC tag name should appear at most once in the record.';
        default:
            return 'Fix the record syntax so it parses as a valid DMARC policy.';
    }
}

export function dmarcExplanation(dmarc: DNSHealthDMARC): string | null {
    if (dmarc.status === 'unchecked') {
        return 'DMARC has not been checked on this domain yet.';
    }
    const warns = dmarcWarningCopy(dmarc.warnings);
    const join = (parts: (string | null | undefined)[]) => parts.filter(Boolean).join(' ');

    if (dmarc.status === 'missing') {
        return 'No DMARC record. Publish a TXT record at _dmarc.<domain>, starting with v=DMARC1; p=none; rua=mailto:...';
    }
    if (dmarc.status === 'subdomain_not_enforced' && dmarc.parsed) {
        const org = dmarc.lookup_host ?? 'the organizational domain';
        const parsed = dmarc.parsed;
        const inheritsOrgP = parsed.sp_default && parsed.effective_from === 'p';
        const lead = inheritsOrgP
            ? `The organizational record has no sp, so p=${parsed.p} applies to this subdomain.`
            : `The organizational record sets sp=${parsed.sp ?? 'none'}, so receivers don't block spoofed mail for this subdomain.`;
        return join([
            lead,
            `To protect it, set sp=quarantine or sp=reject on ${org}, or publish a DMARC record at this subdomain.`,
        ]);
    }
    if (dmarc.status === 'none') {
        if (dmarc.parsed?.p_implicit) {
            return join(['No policy tag, so receivers treat it as p=none (monitor only).', ...warns]);
        }
        return join([
            "DMARC is set to monitor only (p=none), so receivers won't block spoofed mail. Once your reports look clean, move to p=quarantine, then p=reject.",
            ...warns,
        ]);
    }
    if (dmarc.status === 'ok' && dmarc.parsed) {
        return join([dmarcEnforcementSummary(dmarcEffectivePolicy(dmarc.parsed)), ...warns]);
    }
    if (dmarc.status === 'multiple') {
        const n = dmarc.record_count ?? 2;
        const recordWord = n === 1 ? 'record' : 'records';
        return `There ${n === 1 ? 'is' : 'are'} ${n} DMARC ${recordWord} at this name. Receivers ignore all of them. Merge into one v=DMARC1 record.`;
    }
    if (dmarc.status === 'invalid') {
        return dmarcInvalidFix(dmarc.reason);
    }
    if (dmarc.status === 'error') {
        const reason = dmarc.reason && dmarcErrorReasonLabels[dmarc.reason];
        return reason
            ? `Couldn't check DMARC. ${reason}. We'll retry on the next check, or choose Check now.`
            : "Couldn't check DMARC. We'll retry on the next check, or choose Check now.";
    }
    if (!dmarcStatusBadgeLabels[dmarc.status]) {
        return dnsUnrecognizedText;
    }
    return warns.length ? warns.join(' ') : null;
}

function DmarcRecordBlock({ record }: { record: string }) {
    const tags = record
        .split(';')
        .map((part) => part.trim())
        .filter((part) => part.length > 0);
    return (
        <div className="max-w-full rounded-md border border-stone-950/10 bg-stone-50/80 px-3 py-2 dark:border-white/10 dark:bg-stone-900/40">
            <p className="m-0 min-w-0 font-mono text-sm text-stone-800 dark:text-stone-200">
                {tags.map((tag, index) => (
                    <span
                        key={index}
                        className="inline-block max-w-full break-words align-top [overflow-wrap:anywhere]"
                    >
                        {tag}
                        {index < tags.length - 1 ? (
                            <>
                                ;<wbr />{' '}
                            </>
                        ) : null}
                    </span>
                ))}
            </p>
        </div>
    );
}

function DmarcParsedSummary({ parsed }: { parsed: DNSHealthDMARCParsed }) {
    const pctText = parsed.pct_default ? '100 (default)' : String(parsed.pct);
    return (
        <dl className="grid gap-2 text-sm text-stone-700 dark:text-stone-300">
            <div className="flex flex-wrap gap-x-2">
                <dt className="text-stone-500 dark:text-stone-400">Policy</dt>
                <dd>{dmarcPolicyRowLabel(parsed)}</dd>
            </div>
            <div className="flex flex-wrap gap-x-2">
                <dt className="text-stone-500 dark:text-stone-400">Subdomain policy</dt>
                <dd>{dmarcSubdomainPolicyRow(parsed)}</dd>
            </div>
            <div className="flex flex-wrap gap-x-2">
                <dt className="text-stone-500 dark:text-stone-400">Applies to (percent of mail)</dt>
                <dd>{pctText}</dd>
            </div>
            <div className="flex flex-wrap gap-x-2">
                <dt className="text-stone-500 dark:text-stone-400">DKIM alignment</dt>
                <dd>{dmarcAlignmentDisplay(parsed.adkim, parsed.adkim_default)}</dd>
            </div>
            <div className="flex flex-wrap gap-x-2">
                <dt className="text-stone-500 dark:text-stone-400">SPF alignment</dt>
                <dd>{dmarcAlignmentDisplay(parsed.aspf, parsed.aspf_default)}</dd>
            </div>
        </dl>
    );
}

export function DmarcDetailBody({ dmarc }: { dmarc: DNSHealthDMARCSnap }) {
    const note = dmarcLookupNote(dmarc);
    const rua = dmarcRuaCopy(dmarc.parsed);
    const multipleRecords = dmarc.status === 'multiple' && (dmarc.records?.length ?? 0) > 0;
    const showSingleRecord = Boolean(dmarc.record && dmarc.status !== 'missing' && !multipleRecords);

    return (
        <div className="flex min-w-0 flex-col gap-3">
            {note && <p className="text-sm text-stone-600 dark:text-stone-400">{note}</p>}
            {dmarc.parsed && <DmarcParsedSummary parsed={dmarc.parsed} />}
            {rua && <p className="text-sm text-stone-600 dark:text-stone-400">{rua}</p>}
            {multipleRecords && (
                <div className="flex flex-col gap-2">
                    <p className="text-sm text-stone-500 dark:text-stone-400">
                        {dmarc.record_count ?? dmarc.records!.length} DMARC records
                    </p>
                    {dmarc.records!.map((rec, index) => (
                        <div key={index}>
                            <p className="text-sm text-stone-500 dark:text-stone-400">Record {index + 1}</p>
                            <DmarcRecordBlock record={rec} />
                        </div>
                    ))}
                </div>
            )}
            {showSingleRecord && (
                <div>
                    <p className="text-sm text-stone-500 dark:text-stone-400">Record</p>
                    <DmarcRecordBlock record={dmarc.record!} />
                </div>
            )}
        </div>
    );
}

export function DmarcCheckBlock({ dmarc, stale }: { dmarc: DNSHealthDMARC; stale?: boolean }) {
    const snapshot = dmarc.status !== 'error' ? dmarc : null;
    const showDetail =
        snapshot &&
        (snapshot.record ||
            (snapshot.records?.length ?? 0) > 0 ||
            snapshot.parsed ||
            snapshot.lookup_source === 'organizational' ||
            snapshot.status === 'missing' ||
            snapshot.status === 'multiple');
    const lastGoodStale =
        dmarc.status === 'error' && dmarc.last_good_at ? dnsHealthLastGoodStale(dmarc.last_good_at) : false;

    return (
        <DNSHealthCheckBlock
            title="DMARC policy"
            status={dmarc.status}
            badgeLabel={dmarcBadgeLabel(dmarc)}
            badgeTone={dmarcBadgeTone(dmarc)}
            unrecognized={dmarcUnrecognized(dmarc)}
            detail={dmarcExplanation(dmarc)}
            stale={stale}
            lastGoodStale={lastGoodStale}
            lastGoodAt={dmarc.status === 'error' && dmarc.last_good ? dmarc.last_good_at : undefined}
            lastGood={
                dmarc.status === 'error' && dmarc.last_good ? <DmarcDetailBody dmarc={dmarc.last_good} /> : undefined
            }
        >
            {showDetail && <DmarcDetailBody dmarc={snapshot} />}
        </DNSHealthCheckBlock>
    );
}
