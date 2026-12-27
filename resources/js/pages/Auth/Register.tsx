import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

export default function Register() {
    return (
        <div className="mx-auto max-w-md">
            <h1 className="font-serif text-3xl">Create an account</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                Your account gets four seed addresses. Inbound Parse uses any of them to start a placement check.
            </p>
            <Form action="/register" method="post" className="mt-8 space-y-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="First name" name="first_name" type="text" error={errors.first_name} />
                        <Field label="Last name" name="last_name" type="text" error={errors.last_name} />
                        <Field label="Email" name="email" type="email" error={errors.email} />
                        <Field label="Password" name="password" type="password" error={errors.password} />
                        <Field
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            error={errors.password_confirmation}
                        />
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                        >
                            Create account
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

Register.layout = (page: ReactNode) => pageLayout(page);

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
