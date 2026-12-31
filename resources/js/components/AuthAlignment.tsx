export type AlignState = 'aligned' | 'not_aligned' | 'unknown';

export type SeedAuthAlignmentData = {
    from_domain: string;
    comparison_basis: string;
    spf_alignment_mode: 'relaxed' | 'strict';
    dkim_alignment_mode: 'relaxed' | 'strict';
    spf: {
        result: string;
        domain: string;
        authenticated: boolean;
        aligned: AlignState;
    };
    dkim: Array<{
        domain: string;
        selector: string;
        valid: boolean;
        valid_known: boolean;
        aligned: AlignState;
    }>;
    authenticated_alignment?: {
        spf: boolean;
        dkim: boolean;
    };
};

function alignLabel(state: AlignState): string {
    switch (state) {
        case 'aligned':
            return 'Aligned';
        case 'not_aligned':
            return 'Not aligned';
        default:
            return 'Unknown';
    }
}

function modeLabel(mode: string): string {
    return mode === 'strict' ? 'strict' : 'relaxed';
}

function signatureValidity(sig: SeedAuthAlignmentData['dkim'][number]): string {
    if (!sig.valid_known) {
        return 'unknown';
    }
    return sig.valid ? 'valid' : 'invalid';
}

type Props = { alignment: SeedAuthAlignmentData };

export function AuthAlignmentPanel({ alignment }: Props) {
    const hasDKIM = (alignment.dkim?.length ?? 0) > 0;

    return (
        <section className="mt-6 rounded-lg border border-stone-200 bg-stone-50/80 p-5 dark:border-stone-700 dark:bg-stone-950/40">
            <h3 className="text-sm font-medium">SPF and DKIM alignment with From</h3>
            <p className="mt-1 text-xs text-stone-500 dark:text-stone-400">{alignment.comparison_basis}</p>
            {alignment.from_domain && (
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-300">
                    From domain: <span className="font-mono">{alignment.from_domain}</span>
                </p>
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
                                    · domain <span className="font-mono">{alignment.spf.domain}</span>
                                </>
                            )}
                        </div>
                        <div>Alignment: {alignLabel(alignment.spf.aligned)}</div>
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
                                {(alignment.dkim ?? []).map((sig) => (
                                    <li
                                        key={`${sig.domain}-${sig.selector}`}
                                        className="rounded border border-stone-200/80 bg-white px-3 py-2 dark:border-stone-800 dark:bg-stone-900"
                                    >
                                        <div className="font-mono text-xs">{sig.domain}</div>
                                        <div className="mt-1 text-stone-600 dark:text-stone-300">
                                            Selector {sig.selector} · {signatureValidity(sig)} ·{' '}
                                            {alignLabel(sig.aligned)}
                                        </div>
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
