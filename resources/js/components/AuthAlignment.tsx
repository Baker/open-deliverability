export type AlignState = 'aligned' | 'not_aligned' | 'unknown';

export type AlignmentMode = 'relaxed' | 'strict' | 'unknown';

export type SeedAuthAlignmentData = {
    from_domain: string;
    from_domain_unicode?: string;
    comparison_basis: string;
    auth_dmarc_display?: string;
    spf_alignment_mode: AlignmentMode;
    dkim_alignment_mode: AlignmentMode;
    spf: {
        result: string;
        domain: string;
        authenticated: boolean;
        aligned: AlignState;
        why?: string;
    };
    dkim: Array<{
        domain: string;
        selector: string;
        valid: boolean;
        valid_known: boolean;
        failed: boolean;
        error?: string;
        aligned: AlignState;
        why?: string;
        domain_from_header?: boolean;
        selector_from_header?: boolean;
    }>;
    authenticated_alignment?: {
        spf: boolean;
        dkim: boolean;
    };
};

function modeLabel(mode: AlignmentMode): string {
    if (mode === 'strict') {
        return 'strict';
    }
    if (mode === 'unknown') {
        return 'unknown';
    }
    return 'relaxed';
}

function signatureValidity(sig: SeedAuthAlignmentData['dkim'][number]): string {
    if (!sig.valid_known) {
        return 'signature validity unknown';
    }
    return sig.valid ? 'signature valid' : 'signature invalid';
}

function spfAlignmentLine(spf: SeedAuthAlignmentData['spf']): string {
    if (spf.aligned === 'unknown') {
        return 'Unknown';
    }
    if (spf.aligned === 'not_aligned') {
        return spf.why ? `Not aligned — ${spf.why}` : 'Not aligned';
    }
    if (!spf.authenticated) {
        return `Domain matches, but SPF ${spf.result}`;
    }
    return 'Aligned';
}

function dkimAlignmentLine(sig: SeedAuthAlignmentData['dkim'][number]): string {
    if (sig.failed) {
        if (sig.aligned === 'aligned' && sig.domain) {
            return `Domain matches, but the signature failed`;
        }
        return 'Unknown';
    }
    if (sig.aligned === 'unknown') {
        return 'Unknown';
    }
    if (sig.aligned === 'not_aligned') {
        return sig.why ? `Not aligned — ${sig.why}` : 'Not aligned';
    }
    if (sig.valid_known && !sig.valid) {
        return 'Domain matches, but the signature is invalid';
    }
    return 'Aligned';
}

function domainOrUnknown(domain: string): string {
    return domain || 'unknown';
}

type Props = { alignment: SeedAuthAlignmentData };

export function AuthAlignmentPanel({ alignment }: Props) {
    const hasDKIM = (alignment.dkim?.length ?? 0) > 0;

    return (
        <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">SPF and DKIM alignment with From</h3>
            <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">{alignment.comparison_basis}</p>
            {alignment.from_domain ? (
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-300">
                    From domain:{' '}
                    {alignment.from_domain_unicode ? (
                        <>
                            <span className="font-mono">{alignment.from_domain_unicode}</span> (
                            <span className="font-mono">{alignment.from_domain}</span>)
                        </>
                    ) : (
                        <span className="font-mono">{alignment.from_domain}</span>
                    )}
                </p>
            ) : (
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-300">Couldn&apos;t read the From address</p>
            )}

            <dl className="mt-4 grid gap-4 text-sm sm:grid-cols-2">
                <div>
                    <dt className="text-stone-500 dark:text-stone-400">
                        SPF ({modeLabel(alignment.spf_alignment_mode)})
                    </dt>
                    <dd className="mt-1 space-y-0.5">
                        <div>
                            Result: <span className="font-medium">{alignment.spf.result}</span>
                            {alignment.spf.domain && (
                                <>
                                    {' '}
                                    · MAIL FROM (Return-Path) domain{' '}
                                    <span className="font-mono">{alignment.spf.domain}</span>
                                </>
                            )}
                        </div>
                        <div>Alignment: {spfAlignmentLine(alignment.spf)}</div>
                    </dd>
                </div>
                <div>
                    <dt className="text-stone-500 dark:text-stone-400">
                        DKIM ({modeLabel(alignment.dkim_alignment_mode)})
                    </dt>
                    <dd className="mt-1">
                        {!hasDKIM ? (
                            <span className="text-stone-600 dark:text-stone-300">No signature details stored</span>
                        ) : (
                            <ul className="space-y-2">
                                {(alignment.dkim ?? []).map((sig, index) => (
                                    <li
                                        key={`${sig.domain}-${sig.selector}-${index}`}
                                        className="rounded border border-stone-200/80 bg-white px-3 py-2 dark:border-stone-800 dark:bg-stone-900"
                                    >
                                        {sig.failed ? (
                                            <>
                                                <div className="font-medium text-stone-900 dark:text-stone-100">
                                                    Signature failed
                                                </div>
                                                {sig.error ? (
                                                    <p className="mt-1 text-xs text-stone-600 dark:text-stone-300">
                                                        {sig.error}
                                                    </p>
                                                ) : null}
                                                <div className="mt-1 font-mono text-xs">
                                                    {domainOrUnknown(sig.domain)}
                                                    {sig.domain_from_header ? ' (from header)' : ''}
                                                </div>
                                                <div className="mt-1 text-stone-600 dark:text-stone-300">
                                                    Selector {sig.selector}
                                                    {sig.selector_from_header ? ' (from header)' : ''}
                                                </div>
                                            </>
                                        ) : (
                                            <>
                                                <div className="font-mono text-xs">{domainOrUnknown(sig.domain)}</div>
                                                <div className="mt-1 text-stone-600 dark:text-stone-300">
                                                    Selector {sig.selector} · {signatureValidity(sig)} ·{' '}
                                                    {dkimAlignmentLine(sig)}
                                                </div>
                                            </>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </dd>
                </div>
            </dl>

            {alignment.authenticated_alignment && (
                <div className="mt-4 rounded-md border border-emerald-200 bg-emerald-50 px-3 py-2 text-sm text-emerald-950 dark:border-emerald-900 dark:bg-emerald-950/40 dark:text-emerald-100">
                    <p className="font-medium">Authenticated alignment</p>
                    <p className="mt-1 text-emerald-900/90 dark:text-emerald-200/90">
                        {[
                            alignment.authenticated_alignment.spf && 'SPF passes and aligns',
                            alignment.authenticated_alignment.dkim && 'DKIM passes and aligns',
                        ]
                            .filter(Boolean)
                            .join(' · ')}
                    </p>
                </div>
            )}
        </section>
    );
}
