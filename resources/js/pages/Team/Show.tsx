import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { leadClass, pageClass, pageHeaderClass, pageTitleClass, primaryButtonClass, sectionTitleClass } from '../../ui';

type Props = {
    team: { id: number; name: string; role: string } | null;
    can_manage: boolean;
};

export default function Show({ team, can_manage }: Props) {
    return (
        <div className={pageClass}>
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Overview</h1>
                <p className={leadClass}>
                    {team
                        ? `People on ${team.name} share this team's monitors, groups, and seed addresses.`
                        : 'You are not on a team.'}
                </p>
                {team && (
                    <p>
                        <Link
                            href="/team/members"
                            className="text-base text-stone-800 underline-offset-2 hover:underline sm:text-sm dark:text-stone-200"
                        >
                            Members
                        </Link>
                    </p>
                )}
            </div>

            {team && can_manage && (
                <section className="flex flex-col gap-4">
                    <h2 className={sectionTitleClass}>Name</h2>
                    <Form action="/team" method="post" className="flex max-w-sm flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Team name" name="name" defaultValue={team.name} error={errors.name} />
                                <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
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
