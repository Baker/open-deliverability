import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';

type Member = {
    id: number;
    display_name: string;
    email: string;
    role: string;
};

type Invitation = {
    id: number;
    email: string;
    role: string;
    expires_label: string;
};

type Props = {
    team: { id: number; name: string; role: string };
    members: Member[];
    invitations: Invitation[];
    can_manage: boolean;
};

export default function Members({ team, members, invitations, can_manage }: Props) {
    return (
        <div className="space-y-10">
            <div>
                <p className="text-sm">
                    <Link
                        href="/team"
                        className="text-stone-800 underline-offset-2 hover:underline dark:text-stone-200"
                    >
                        Team
                    </Link>
                </p>
                <div className="mt-2 flex flex-wrap items-end justify-between gap-3">
                    <h1 className="font-serif text-3xl">Members</h1>
                    {can_manage && <InviteMemberDialog />}
                </div>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    People on {team.name} share this team's monitors, groups, and seed addresses.
                </p>
            </div>

            <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                {members.map((member) => {
                    const canEdit = can_manage && (team.role === 'owner' || member.role !== 'owner');
                    return (
                        <li
                            key={member.id}
                            className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                        >
                            <div>
                                <p className="font-medium">{member.display_name}</p>
                                <p className="text-sm text-stone-500 dark:text-stone-400">
                                    {member.email} · {displayName(member.role)}
                                </p>
                            </div>
                            {canEdit && (
                                <div className="flex items-start gap-2 sm:ml-auto">
                                    <Form action={`/team/members/${member.id}`} method="post">
                                        {({ errors, processing }) => (
                                            <div className="flex flex-col items-end gap-1">
                                                <div className="flex items-center gap-2">
                                                    <select
                                                        name="role"
                                                        defaultValue={member.role}
                                                        aria-label={`Role for ${member.display_name}`}
                                                        className="rounded-md border border-stone-300 bg-white px-2 py-1.5 text-sm dark:border-stone-700 dark:bg-stone-950"
                                                    >
                                                        {team.role === 'owner' && <option value="owner">Owner</option>}
                                                        <option value="admin">Admin</option>
                                                        <option value="member">Member</option>
                                                    </select>
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        aria-label={`Save role for ${member.display_name}`}
                                                        className="rounded-md border border-stone-300 px-3 py-1.5 text-sm hover:bg-stone-50 dark:border-stone-700 dark:hover:bg-stone-800"
                                                    >
                                                        Save role
                                                    </button>
                                                </div>
                                                {errors.member_role && (
                                                    <span className="max-w-52 text-right text-sm text-red-700 dark:text-red-300">
                                                        {errors.member_role}
                                                    </span>
                                                )}
                                            </div>
                                        )}
                                    </Form>
                                    <ConfirmDelete
                                        action={`/team/members/${member.id}`}
                                        title={`Remove ${member.display_name}?`}
                                        label={`Remove ${member.display_name}`}
                                    >
                                        <p>
                                            {member.display_name} will lose access to this team's monitors, groups, and
                                            seed addresses.
                                        </p>
                                    </ConfirmDelete>
                                </div>
                            )}
                        </li>
                    );
                })}
            </ul>

            {can_manage && (
                <section>
                    <h2 className="font-serif text-2xl">Pending invitations</h2>
                    {invitations.length === 0 ? (
                        <p className="mt-6 text-sm text-stone-600 dark:text-stone-400">No pending invitations.</p>
                    ) : (
                        <ul className="mt-6 divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                            {invitations.map((invitation) => (
                                <li
                                    key={invitation.id}
                                    className="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                                >
                                    <div>
                                        <p className="font-medium">{invitation.email}</p>
                                        <p className="text-sm text-stone-500 dark:text-stone-400">
                                            {displayName(invitation.role)} · {invitation.expires_label}
                                        </p>
                                    </div>
                                    <ConfirmDelete
                                        action={`/team/invitations/${invitation.id}`}
                                        title={`Cancel invitation for ${invitation.email}?`}
                                        label={`Cancel invitation for ${invitation.email}`}
                                        confirm="Cancel invitation"
                                    >
                                        <p>
                                            {invitation.email} will not be able to join this team from that invitation.
                                        </p>
                                    </ConfirmDelete>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            )}
        </div>
    );
}

function InviteMemberDialog() {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleId = useId();
    const [session, setSession] = useState(0);
    const { errors } = usePage().props;
    const inviteFailed = Boolean(errors.email || errors.role);

    useEffect(() => {
        if (inviteFailed) dialog.current?.showModal();
    }, [inviteFailed]);

    return (
        <>
            <button
                type="button"
                onClick={() => {
                    setSession((value) => value + 1);
                    dialog.current?.showModal();
                }}
                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
            >
                Invite Member
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(32rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg border border-stone-200 bg-white p-6 text-stone-900 shadow-lg backdrop:bg-stone-900/40 dark:border-stone-800 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h2 id={titleId} className="font-serif text-2xl">
                    Invite Member
                </h2>
                <div key={session}>
                    <Form
                        action="/team/invitations"
                        method="post"
                        resetOnSuccess
                        className="mt-6 space-y-4"
                        onSuccess={() => dialog.current?.close()}
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm">
                                    <span className="font-medium">Email</span>
                                    <input
                                        name="email"
                                        type="email"
                                        className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                    />
                                    {errors.email && (
                                        <span className="mt-1 block text-red-700 dark:text-red-300">
                                            {errors.email}
                                        </span>
                                    )}
                                </label>
                                <label className="block text-sm">
                                    <span className="font-medium">Role</span>
                                    <select
                                        name="role"
                                        defaultValue="member"
                                        className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                                    >
                                        <option value="member">Member</option>
                                        <option value="admin">Admin</option>
                                    </select>
                                    {errors.role && (
                                        <span className="mt-1 block text-red-700 dark:text-red-300">{errors.role}</span>
                                    )}
                                </label>
                                <div className="flex justify-end gap-2">
                                    <button
                                        type="button"
                                        onClick={() => dialog.current?.close()}
                                        className="rounded-md border border-stone-300 px-3 py-1.5 text-sm text-stone-800 hover:bg-stone-50 dark:border-stone-700 dark:text-stone-200 dark:hover:bg-stone-800"
                                    >
                                        Cancel
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                                    >
                                        Send invitation
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </div>
            </dialog>
        </>
    );
}

Members.layout = (page: ReactNode) => pageLayout(page);
