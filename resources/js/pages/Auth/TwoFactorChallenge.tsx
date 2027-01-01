import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function TwoFactorChallenge() {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Two-factor authentication</h1>
                <p className={leadClass}>Enter the code from your authenticator app, or one of your recovery codes.</p>
            </div>
            <Form action="/two-factor-challenge" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field
                            label="Authentication code"
                            name="code"
                            autoComplete="one-time-code"
                            error={errors.code}
                        />
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Continue
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

TwoFactorChallenge.layout = (page: ReactNode) => pageLayout(page);
