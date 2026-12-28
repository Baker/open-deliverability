import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Confirm your email</h1>
                <p className={leadClass}>
                    We sent a confirmation link to {email}. Open it to finish changing this address.
                </p>
            </div>
            <Form action="/email/verification-notification" method="post">
                {({ processing }) => (
                    <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                        Resend confirmation link
                    </button>
                )}
            </Form>
        </div>
    );
}

VerifyEmail.layout = (page: ReactNode) => pageLayout(page);
