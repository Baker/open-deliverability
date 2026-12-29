import { Form } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { Time } from '../../components/TimeCell';
import UserSettingsLayout, { UserSettingsSection } from '../../components/UserSettingsLayout';
import {
    compactSecondaryButtonClass,
    errorClass,
    fieldClass,
    labelClass,
    labelTextClass,
    leadClass,
    panelClass,
    primaryButtonClass,
} from '../../ui';

type Setup = {
    qrCode: string;
    key: string;
};

type Props = {
    enabled: boolean;
    setup: Setup | null;
    recoveryCodes: string[] | null;
    recoveryCodesGeneratedAt: string | null;
    recoveryCodesFilename: string | null;
    recoveryCodesRemaining: number | null;
};

export default function Security({
    enabled,
    setup,
    recoveryCodes,
    recoveryCodesGeneratedAt,
    recoveryCodesFilename,
    recoveryCodesRemaining,
}: Props) {
    return (
        <UserSettingsLayout current="security" title="Security">
            <UserSettingsSection title="Password">
                <Form action="/user/password" method="post" className="flex max-w-sm flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <Field
                                label="Current password"
                                name="current_password"
                                type="password"
                                error={errors.current_password}
                            />
                            <Field label="New password" name="password" type="password" error={errors.password} />
                            <Field
                                label="Confirm password"
                                name="password_confirmation"
                                type="password"
                                error={errors.password_confirmation}
                            />
                            <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                                Update password
                            </button>
                        </>
                    )}
                </Form>
            </UserSettingsSection>

            <UserSettingsSection title="Two-factor authentication">
                <p className={`${leadClass} leading-relaxed`}>
                    After your password, sign-in asks for a code from an authenticator app. Recovery codes let you in if
                    that phone is gone.
                </p>

                {!enabled && !setup && (
                    <Form action="/user/security/two-factor" method="post">
                        {({ processing }) => (
                            <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                                Enable two-factor authentication
                            </button>
                        )}
                    </Form>
                )}

                {setup && (
                    <div className={`${panelClass} flex flex-col gap-4`}>
                        <h3 className="text-base font-medium text-stone-500 sm:text-sm dark:text-stone-400">
                            Scan this code
                        </h3>
                        <div
                            className="inline-block rounded-md bg-white p-3"
                            dangerouslySetInnerHTML={{ __html: setup.qrCode }}
                        />
                        <p className={leadClass}>
                            If you cannot scan it, enter this setup key: <span className="font-mono">{setup.key}</span>
                        </p>
                        <Form
                            action="/user/security/two-factor/confirm"
                            method="post"
                            className="flex max-w-sm flex-col gap-4"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <label className={labelClass}>
                                        <span className={labelTextClass}>Authentication code</span>
                                        <input
                                            name="code"
                                            type="text"
                                            autoComplete="one-time-code"
                                            className={`mt-1 ${fieldClass}`}
                                        />
                                        {errors.code && <span className={errorClass}>{errors.code}</span>}
                                    </label>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className={`w-fit ${primaryButtonClass}`}
                                    >
                                        Confirm
                                    </button>
                                </>
                            )}
                        </Form>
                        <div>
                            <ConfirmDelete
                                action="/user/security/two-factor"
                                title="Cancel setup?"
                                label="Cancel setup"
                                confirm="Cancel setup"
                                appearance="button"
                            >
                                <p>Two-factor authentication stays off, and this setup key stops working.</p>
                            </ConfirmDelete>
                        </div>
                    </div>
                )}

                {enabled && (
                    <div className="flex flex-col gap-6">
                        {recoveryCodes && recoveryCodes.length > 0 ? (
                            <RecoveryCodesReveal codes={recoveryCodes} filename={recoveryCodesFilename} />
                        ) : (
                            <RecoveryCodesHidden
                                generatedAt={recoveryCodesGeneratedAt}
                                remaining={recoveryCodesRemaining}
                            />
                        )}
                        <div className="flex flex-wrap gap-3">
                            <ConfirmDelete
                                action="/user/security/two-factor/recovery-codes"
                                title="Generate new recovery codes?"
                                label="Generate new recovery codes"
                                confirm="Generate new recovery codes"
                                appearance="button"
                                method="post"
                            >
                                <p>
                                    The current recovery codes stop working. Store the new set somewhere you can reach.
                                </p>
                            </ConfirmDelete>
                            <ConfirmDelete
                                action="/user/security/two-factor"
                                title="Disable two-factor authentication?"
                                label="Disable two-factor authentication"
                                confirm="Disable two-factor authentication"
                                appearance="button"
                            >
                                <p>This account will sign in with a password only.</p>
                            </ConfirmDelete>
                        </div>
                    </div>
                )}
            </UserSettingsSection>
        </UserSettingsLayout>
    );
}

Security.layout = (page: ReactNode) => pageLayout(page);

function RecoveryCodesReveal({ codes, filename }: { codes: string[]; filename: string | null }) {
    const [copied, setCopied] = useState(false);

    async function copyCodes() {
        try {
            await navigator.clipboard.writeText(codes.join('\n'));
            setCopied(true);
        } catch {
            setCopied(false);
        }
    }

    function downloadCodes() {
        const blob = new Blob([codes.join('\n') + '\n'], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = filename ?? 'recovery-codes.txt';
        link.click();
        URL.revokeObjectURL(url);
    }

    return (
        <div className="flex flex-col gap-4">
            <p className={leadClass}>
                Two-factor authentication is on. Store these recovery codes somewhere you can reach without your phone.
                Each code works once. This page shows them only now.
            </p>
            <ul role="list" className="grid gap-2 font-mono text-base sm:grid-cols-2 sm:text-sm">
                {codes.map((code) => (
                    <li
                        key={code}
                        className="rounded-md bg-white px-3 py-2 ring-1 ring-stone-950/10 dark:bg-stone-900 dark:ring-white/10"
                    >
                        {code}
                    </li>
                ))}
            </ul>
            <div className="flex flex-wrap gap-3">
                <button
                    type="button"
                    onClick={() => {
                        void copyCodes();
                    }}
                    className={compactSecondaryButtonClass}
                >
                    {copied ? 'Copied' : 'Copy recovery codes'}
                </button>
                <button type="button" onClick={downloadCodes} className={compactSecondaryButtonClass}>
                    Download recovery codes
                </button>
            </div>
        </div>
    );
}

function RecoveryCodesHidden({ generatedAt, remaining }: { generatedAt: string | null; remaining: number | null }) {
    return (
        <div className="flex flex-col gap-2">
            <p className={leadClass}>Two-factor authentication is on.</p>
            {remaining === 0 ? (
                <p className={leadClass}>No recovery codes remain. Generate a new set before you need one.</p>
            ) : (
                remaining !== null && (
                    <p className={`${leadClass} tabular-nums`}>
                        {remaining === 1 ? '1 recovery code remains.' : `${remaining} recovery codes remain.`}
                    </p>
                )
            )}
            {generatedAt && (
                <p className={leadClass}>
                    <Time value={generatedAt} prefix="Recovery codes last generated" />
                </p>
            )}
        </div>
    );
}
