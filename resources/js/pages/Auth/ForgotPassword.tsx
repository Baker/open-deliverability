import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function ForgotPassword() {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Forgot password</h1>
                <p className={leadClass}>
                    Enter the email on the account. If it matches, we will send a reset link.
                </p>
            </div>
            <Form action="/forgot-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" name="email" type="email" autoComplete="username" error={errors.email} />
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Email reset link
                        </button>
                    </>
                )}
            </Form>
            <p className={leadClass}>
                <Link href="/login" className="underline">
                    Back to log in
                </Link>
            </p>
        </div>
    );
}

ForgotPassword.layout = (page: ReactNode) => pageLayout(page);
