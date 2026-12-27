import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

export default function ConfirmPassword() {
    return (
        <div className="mx-auto max-w-md">
            <h1 className="font-serif text-3xl">Confirm your password</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                This page holds security settings. Enter your password to continue.
            </p>
            <Form action="/confirm-password" method="post" className="mt-8 space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Password" name="password" type="password" error={errors.password} />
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
        </div>
    );
}

ConfirmPassword.layout = (page: ReactNode) => pageLayout(page);

function Field({ label, name, type, error }: { label: string; name: string; type: string; error?: string }) {
    return (
        <label className="block text-sm">
            <span className="font-medium">{label}</span>
            <input
                name={name}
                type={type}
                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
            />
            {error && <span className="mt-1 block text-red-700 dark:text-red-300">{error}</span>}
        </label>
    );
}
