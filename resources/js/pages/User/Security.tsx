import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import UserSettingsLayout from '../../components/UserSettingsLayout';

type Setup = {
    qrCode: string;
    key: string;
};

type Props = {
    enabled: boolean;
    setup: Setup | null;
    recoveryCodes: string[] | null;
};

export default function Security({ enabled, setup, recoveryCodes }: Props) {
    return (
        <UserSettingsLayout current="security" title="Security">
            <section>
                <h2 className="font-serif text-2xl">Password</h2>
                <Form action="/user/password" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <Field label="Current password" name="current_password" error={errors.current_password} />
                            <Field label="New password" name="password" error={errors.password} />
                            <Field
                                label="Confirm password"
                                name="password_confirmation"
                                error={errors.password_confirmation}
                            />
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Update password
                            </button>
                        </>
                    )}
                </Form>
            </section>

            <section className="mt-12">
                <h2 className="font-serif text-2xl">Two-factor authentication</h2>
                <p className="mt-2 text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                    After your password, sign-in asks for a code from an authenticator app. Recovery codes let you in if
                    that phone is gone.
                </p>

                {!enabled && !setup && (
                    <Form action="/user/security/two-factor" method="post" className="mt-8">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Enable two-factor authentication
                            </button>
                        )}
                    </Form>
                )}

                {setup && (
                    <div className="mt-8 rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                        <h3 className="text-sm font-medium text-stone-500 dark:text-stone-400">Scan this code</h3>
                        <div
                            className="mt-4 inline-block rounded-md bg-white p-3"
                            dangerouslySetInnerHTML={{ __html: setup.qrCode }}
                        />
                        <p className="mt-4 text-sm text-stone-600 dark:text-stone-400">
                            If you cannot scan it, enter this setup key: <span className="font-mono">{setup.key}</span>
                        </p>
                        <Form action="/user/security/two-factor/confirm" method="post" className="mt-6 space-y-4">
                            {({ errors, processing }) => (
                                <>
                                    <label className="block text-sm">
                                        <span className="font-medium">Authentication code</span>
                                        <input
                                            name="code"
                                            type="text"
                                            autoComplete="one-time-code"
                                            className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                        />
                                        {errors.code && (
                                            <span className="mt-1 block text-red-700 dark:text-red-300">
                                                {errors.code}
                                            </span>
                                        )}
                                    </label>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                                    >
                                        Confirm
                                    </button>
                                </>
                            )}
                        </Form>
                        <Form action="/user/security/two-factor" method="delete" className="mt-4">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md border border-stone-300 px-4 py-2 text-sm text-stone-800 hover:bg-stone-50 disabled:opacity-60 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                >
                                    Cancel setup
                                </button>
                            )}
                        </Form>
                    </div>
                )}

                {enabled && (
                    <div className="mt-8 space-y-6">
                        <p className="text-sm text-stone-600 dark:text-stone-400">
                            Two-factor authentication is on. Store these recovery codes somewhere you can reach without
                            your phone. Each code works once.
                        </p>
                        {recoveryCodes && recoveryCodes.length > 0 ? (
                            <ul className="grid gap-2 font-mono text-sm sm:grid-cols-2">
                                {recoveryCodes.map((code) => (
                                    <li
                                        key={code}
                                        className="rounded-md border border-stone-200 bg-white px-3 py-2 dark:border-stone-800 dark:bg-stone-900"
                                    >
                                        {code}
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="text-sm text-stone-600 dark:text-stone-400">
                                No recovery codes remain. Generate a new set before you need one.
                            </p>
                        )}
                        <div className="flex flex-wrap gap-3">
                            <Form action="/user/security/two-factor/recovery-codes" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md border border-stone-300 px-4 py-2 text-sm text-stone-800 hover:bg-stone-50 disabled:opacity-60 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                    >
                                        Generate new recovery codes
                                    </button>
                                )}
                            </Form>
                            <Form action="/user/security/two-factor" method="delete">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md border border-stone-300 px-4 py-2 text-sm text-stone-800 hover:bg-stone-50 disabled:opacity-60 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                    >
                                        Disable two-factor authentication
                                    </button>
                                )}
                            </Form>
                        </div>
                    </div>
                )}
            </section>
        </UserSettingsLayout>
    );
}

Security.layout = (page: ReactNode) => pageLayout(page);

function Field({ label, name, error }: { label: string; name: string; error?: string }) {
    return (
        <label className="block text-sm">
            <span className="font-medium">{label}</span>
            <input
                name={name}
                type="password"
                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
            />
            {error && <span className="mt-1 block text-red-700 dark:text-red-300">{error}</span>}
        </label>
    );
}
