import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function Register() {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Create an account</h1>
                <p className={leadClass}>
                    Your account gets four seed addresses. Inbound Parse uses any of them to start a placement check.
                </p>
            </div>
            <Form action="/register" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="First name" name="first_name" type="text" error={errors.first_name} />
                        <Field label="Last name" name="last_name" type="text" error={errors.last_name} />
                        <Field
                            label="Company name"
                            name="company_name"
                            type="text"
                            autoComplete="organization"
                            error={errors.company_name}
                        />
                        <Field label="Email" name="email" type="email" error={errors.email} />
                        <Field label="Password" name="password" type="password" error={errors.password} />
                        <Field
                            label="Confirm password"
                            name="password_confirmation"
                            type="password"
                            error={errors.password_confirmation}
                        />
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Create account
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

Register.layout = (page: ReactNode) => pageLayout(page);
