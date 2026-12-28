import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';

type Props = {
    token: string;
    team_name: string;
    role: string;
    email: string;
    matches: boolean;
};

export default function Accept({ token, team_name, role, email, matches }: Props) {
    return (
        <div className="mx-auto max-w-md">
            <h1 className="font-serif text-3xl">Join {team_name}</h1>
            <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                This invitation is for {email} as {displayName(role)}.
            </p>
            {matches ? (
                <Form action={`/team-invitations/${token}`} method="post" className="mt-8">
                    {({ errors, processing }) => (
                        <>
                            {errors.email && (
                                <p className="mb-3 text-sm text-red-700 dark:text-red-300">{errors.email}</p>
                            )}
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Accept invitation
                            </button>
                        </>
                    )}
                </Form>
            ) : (
                <p className="mt-8 text-sm text-stone-600 dark:text-stone-400">
                    Sign in as {email} to accept this invitation.
                </p>
            )}
        </div>
    );
}

Accept.layout = (page: ReactNode) => pageLayout(page);
