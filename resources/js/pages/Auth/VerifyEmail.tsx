import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <div className="mx-auto max-w-md">
            <h1 className="font-serif text-3xl">Confirm your email</h1>
            <p className="mt-2 text-sm leading-relaxed text-stone-600 dark:text-stone-400">
                We sent a confirmation link to {email}. Open it to finish changing this address.
            </p>
            <Form action="/email/verification-notification" method="post" className="mt-8">
                {({ processing }) => (
                    <button
                        type="submit"
                        disabled={processing}
                        className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                    >
                        Resend confirmation link
                    </button>
                )}
            </Form>
        </div>
    );
}

VerifyEmail.layout = (page: ReactNode) => pageLayout(page);
