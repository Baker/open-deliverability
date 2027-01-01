import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';
import {
    leadClass,
    listClass,
    listRowStackClass,
    mutedClass,
    pageClass,
    pageHeaderClass,
    pageTitleClass,
    sectionTitleClass,
} from '../../ui';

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
        <div className={pageClass}>
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Teams</h1>
                <p className={leadClass}>
                    These are the teams on this account. You can leave a team, or open a pending invitation.
                </p>
            </div>

            <section className="flex flex-col gap-4">
                <h2 className={sectionTitleClass}>Your teams</h2>
                {teams.length === 0 ? (
                    <p className={leadClass}>You are not on a team.</p>
                ) : (
                    <ul className={listClass}>
                        {teams.map((team) => (
                            <li key={team.id} className={listRowStackClass}>
                                <div className="flex flex-col gap-1">
                                    <p className="font-medium">{team.name}</p>
                                    <p className={mutedClass}>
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

            <section className="flex flex-col gap-4">
                <h2 className={sectionTitleClass}>Pending invitations</h2>
                {invitations.length === 0 ? (
                    <p className={leadClass}>No pending invitations.</p>
                ) : (
                    <ul className={listClass}>
                        {invitations.map((invitation) => (
                            <li key={invitation.token} className={listRowStackClass}>
                                <p className="text-base sm:text-sm">
                                    {invitation.team_name} · {displayName(invitation.role)}
                                </p>
                                <Link
                                    href={`/team-invitations/${invitation.token}`}
                                    className="text-base text-stone-800 underline-offset-2 hover:underline sm:text-sm dark:text-stone-200"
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
