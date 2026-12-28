import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

type Props = {
    team: { id: number; name: string; role: string } | null;
    can_manage: boolean;
};

export default function Show({ team, can_manage }: Props) {
    return (
        <div className="space-y-10">
            <div>
                <h1 className="font-serif text-3xl">Overview</h1>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    {team
                        ? `People on ${team.name} share this team's monitors, groups, and seed addresses.`
                        : 'You are not on a team.'}
                </p>
            </div>

            {team && (
                <p>
                    <Link
                        href="/team/members"
                        className="text-sm text-stone-800 underline-offset-2 hover:underline dark:text-stone-200"
                    >
                        Members
                    </Link>
                </p>
            )}

            {team && can_manage && (
                <section>
                    <h2 className="font-serif text-2xl">Name</h2>
                    <Form action="/team" method="post" className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">
                                    <span className="font-medium">Team name</span>
                                    <input
                                        name="name"
                                        type="text"
                                        defaultValue={team.name}
                                        className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                    />
                                    {errors.name && (
                                        <span className="mt-1 block text-red-700 dark:text-red-300">{errors.name}</span>
                                    )}
                                </label>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                                >
                                    Save name
                                </button>
                            </>
                        )}
                    </Form>
                </section>
            )}
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);
