import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';
import { errorClass, leadClass, pageHeaderClass, pageTitleClass, primaryButtonClass } from '../../ui';

type Props = {
    accept_action: string;
    team_name: string;
    role: string;
    email: string;
    matches: boolean;
};

export default function Accept({ accept_action, team_name, role, email, matches }: Props) {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Join {team_name}</h1>
                <p className={leadClass}>
                    This invitation is for {email} as {displayName(role)}.
                </p>
            </div>
            {matches ? (
                <Form action={accept_action} method="post" className="flex flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            {errors.email && <p className={errorClass}>{errors.email}</p>}
                            <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                                Accept invitation
                            </button>
                        </>
                    )}
                </Form>
            ) : (
                <p className={leadClass}>Sign in as {email} to accept this invitation.</p>
            )}
        </div>
    );
}

Accept.layout = (page: ReactNode) => pageLayout(page);
