import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function ConfirmPassword() {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Confirm your password</h1>
                <p className={leadClass}>This page holds security settings. Enter your password to continue.</p>
            </div>
            <Form action="/confirm-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Password" name="password" type="password" error={errors.password} />
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Confirm
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

ConfirmPassword.layout = (page: ReactNode) => pageLayout(page);
