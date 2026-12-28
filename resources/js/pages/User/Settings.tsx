import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import UserSettingsLayout, { UserSettingsSection } from '../../components/UserSettingsLayout';

type Props = {
    email: string;
    verified: boolean;
    first_name: string | null;
    last_name: string | null;
};

export default function Settings({ email, verified, first_name, last_name }: Props) {
    return (
        <UserSettingsLayout current="settings" title="Settings">
            <UserSettingsSection title="Name">
                <Form action="/user/profile" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                <span className="font-medium">First name</span>
                                <input
                                    name="first_name"
                                    type="text"
                                    defaultValue={first_name ?? ''}
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.first_name && (
                                    <span className="mt-1 block text-red-700 dark:text-red-300">
                                        {errors.first_name}
                                    </span>
                                )}
                            </label>
                            <label className="block text-sm">
                                <span className="font-medium">Last name</span>
                                <input
                                    name="last_name"
                                    type="text"
                                    defaultValue={last_name ?? ''}
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.last_name && (
                                    <span className="mt-1 block text-red-700 dark:text-red-300">
                                        {errors.last_name}
                                    </span>
                                )}
                            </label>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Update name
                            </button>
                        </>
                    )}
                </Form>
            </UserSettingsSection>

            <UserSettingsSection title="Email" spaced>
                {!verified && (
                    <div className="mt-6 rounded-lg border border-stone-200 bg-white p-5 dark:border-stone-800 dark:bg-stone-900">
                        <p className="text-sm text-stone-600 dark:text-stone-400">
                            Confirm {email} from the link we sent. Until then this address stays unverified.
                        </p>
                        <Form action="/email/verification-notification" method="post" className="mt-4">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md border border-stone-300 px-4 py-2 text-sm text-stone-800 hover:bg-stone-50 disabled:opacity-60 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                >
                                    Resend confirmation link
                                </button>
                            )}
                        </Form>
                    </div>
                )}

                <Form action="/user/email" method="post" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <label className="block text-sm">
                                <span className="font-medium">Email</span>
                                <input
                                    name="email"
                                    type="email"
                                    defaultValue={email}
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.email && (
                                    <span className="mt-1 block text-red-700 dark:text-red-300">{errors.email}</span>
                                )}
                            </label>
                            <label className="block text-sm">
                                <span className="font-medium">Current password</span>
                                <input
                                    name="current_password"
                                    type="password"
                                    className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                />
                                {errors.current_password && (
                                    <span className="mt-1 block text-red-700 dark:text-red-300">
                                        {errors.current_password}
                                    </span>
                                )}
                            </label>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Update email
                            </button>
                        </>
                    )}
                </Form>
            </UserSettingsSection>
        </UserSettingsLayout>
    );
}

Settings.layout = (page: ReactNode) => pageLayout(page);
