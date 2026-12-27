import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

export default function Login({ status }: { status?: unknown }) {
    return (
        <div className="mx-auto max-w-md">
            <h1 className="font-serif text-3xl">Log in</h1>
            {typeof status === 'string' && status !== '' && (
                <p className="mt-4 rounded-md border border-stone-200 bg-white px-4 py-3 text-sm text-stone-700 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-300">
                    {status}
                </p>
            )}
            <Form action="/login" method="post" className="mt-8 space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" name="email" type="email" error={errors.email} />
                        <Field label="Password" name="password" type="password" error={errors.password} />
                        <label className="flex items-center gap-2 text-sm text-stone-600 dark:text-stone-400">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
                            Log in
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

Login.layout = (page: ReactNode) => pageLayout(page);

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
