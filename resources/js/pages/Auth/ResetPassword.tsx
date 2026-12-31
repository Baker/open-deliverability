import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Reset password</h1>
                <p className={leadClass}>Choose a new password for this account.</p>
            </div>
            <Form action="/reset-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            defaultValue={email}
                            readOnly
                            error={errors.email}
                        />
                        <Field
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password}
                        />
                        <Field
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            autoComplete="new-password"
                            error={errors.password_confirmation}
                        />
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Reset password
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

ResetPassword.layout = (page: ReactNode) => pageLayout(page);
