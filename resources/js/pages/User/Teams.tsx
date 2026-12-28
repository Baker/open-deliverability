import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';

type Team = {
    id: number;
    name: string;
    role: string;
    current: boolean;
};

type Invitation = {
    token: string;
    team_name: string;
    role: string;
};

type Props = {
    teams: Team[];
    invitations: Invitation[];
};

export default function Teams({ teams, invitations }: Props) {
    return (
        <div className="space-y-10">
            <div>
                <h1 className="font-serif text-3xl">Teams</h1>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    These are the teams on this account. You can leave a team, or open a pending invitation.
                </p>
            </div>

            <section>
                <h2 className="font-serif text-2xl">Your teams</h2>
                {teams.length === 0 ? (
                    <p className="mt-6 text-sm text-stone-600 dark:text-stone-400">You are not on a team.</p>
                ) : (
                    <ul className="mt-6 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                        {teams.map((team) => (
                            <li
                                key={team.id}
                                className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                            >
                                <div>
                                    <p className="font-medium">{team.name}</p>
                                    <p className="text-sm text-stone-500 dark:text-stone-400">
                                        {displayName(team.role)}
                                        {team.current ? ' · Current' : ''}
                                    </p>
                                </div>
                                <ConfirmDelete
                                    action={`/user/teams/${team.id}`}
                                    title={`Leave ${team.name}?`}
                                    label={`Leave ${team.name}`}
                                    confirm="Leave"
                                >
                                    <p>You will lose access to {team.name}'s monitors, groups, and seed addresses.</p>
                                </ConfirmDelete>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            <section>
                <h2 className="font-serif text-2xl">Pending invitations</h2>
                {invitations.length === 0 ? (
                    <p className="mt-6 text-sm text-stone-600 dark:text-stone-400">No pending invitations.</p>
                ) : (
                    <ul className="mt-6 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900">
                        {invitations.map((invitation) => (
                            <li
                                key={invitation.token}
                                className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                            >
                                <p className="text-sm">
                                    {invitation.team_name} · {displayName(invitation.role)}
                                </p>
                                <Link
                                    href={`/team-invitations/${invitation.token}`}
                                    className="text-sm text-stone-800 underline-offset-2 hover:underline dark:text-stone-200"
                                >
                                    View invitation
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </div>
    );
}

Teams.layout = (page: ReactNode) => pageLayout(page);
