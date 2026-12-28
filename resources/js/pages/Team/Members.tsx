import { LockClosedIcon, LockOpenIcon } from '@heroicons/react/16/solid';
import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useId, useRef, useState, type ReactNode } from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { pageLayout } from '../../components/Layout';
import SelectChevron, { selectWrapClass } from '../../components/SelectChevron';
import Tip from '../../components/Tip';
import { displayName } from '../../displayName';
import {
    backLinkClass,
    compactPrimaryButtonClass,
    compactSecondaryButtonClass,
    dialogMdClass,
    errorClass,
    fieldClass,
    labelClass,
    labelTextClass,
    leadClass,
    listClass,
    listRowStackClass,
    bodyTextClass,
    iconClass,
    mutedClass,
    pageClass,
    pageTitleClass,
    primaryButtonClass,
    sectionTitleClass,
    selectClass,
} from '../../ui';

type Member = {
    id: number;
    display_name: string;
    email: string;
    role: string;
    two_factor: boolean;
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
        <div className={pageClass}>
            <div className="flex flex-col gap-2">
                <p className={bodyTextClass}>
                    <Link href="/team" className={backLinkClass}>
                        Overview
                    </Link>
                </p>
                <div className="flex flex-wrap items-end justify-between gap-3">
                    <h1 className={pageTitleClass}>Members</h1>
                    {can_manage && <InviteMemberDialog />}
                </div>
                <p className={leadClass}>
                    People on {team.name} share this team's monitors, groups, and seed addresses.
                </p>
            </div>

            <ul className={listClass}>
                {members.map((member) => {
                    const canEdit = can_manage && (team.role === 'owner' || member.role !== 'owner');
                    return (
                        <li key={member.id} className={listRowStackClass}>
                            <div>
                                <p className="flex items-center gap-1.5 font-medium">
                                    {member.display_name}
                                    <TwoFactorMark enabled={member.two_factor} />
                                </p>
                                <p className={mutedClass}>
                                    {member.email} · {displayName(member.role)}
                                </p>
                            </div>
                            {canEdit && (
                                <div className="flex items-start gap-2 sm:ml-auto">
                                    <Form action={`/team/members/${member.id}`} method="post">
                                        {({ errors, processing }) => (
                                            <div className="flex flex-col items-end gap-1">
                                                <div className="flex items-center gap-2">
                                                    <span className="inline-grid grid-cols-[1fr_--spacing(8)]">
                                                        <select
                                                            name="role"
                                                            defaultValue={member.role}
                                                            aria-label={`Role for ${member.display_name}`}
                                                            className={`${selectClass} col-span-full row-start-1 mt-0 py-1.5 pl-2`}
                                                        >
                                                            {team.role === 'owner' && (
                                                                <option value="owner">Owner</option>
                                                            )}
                                                            <option value="admin">Admin</option>
                                                            <option value="member">Member</option>
                                                        </select>
                                                        <SelectChevron />
                                                    </span>
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        aria-label={`Save role for ${member.display_name}`}
                                                        className={compactSecondaryButtonClass}
                                                    >
                                                        Save role
                                                    </button>
                                                </div>
                                                {errors.member_role && (
                                                    <span className={`max-w-52 text-right ${bodyTextClass} text-red-700 dark:text-red-300`}>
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
                <section className="flex flex-col gap-4">
                    <h2 className={sectionTitleClass}>Pending invitations</h2>
                    {invitations.length === 0 ? (
                        <p className={leadClass}>No pending invitations.</p>
                    ) : (
                        <ul className={listClass}>
                            {invitations.map((invitation) => (
                                <li key={invitation.id} className={listRowStackClass}>
                                    <div>
                                        <p className="font-medium">{invitation.email}</p>
                                        <p className={mutedClass}>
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
                className={primaryButtonClass}
            >
                Invite Member
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className={dialogMdClass}
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <h2 id={titleId} className={sectionTitleClass}>
                    Invite Member
                </h2>
                <div key={session}>
                    <Form
                        action="/team/invitations"
                        method="post"
                        resetOnSuccess
                        className="mt-6 flex flex-col gap-4"
                        onSuccess={() => dialog.current?.close()}
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className={labelClass}>
                                    <span className={labelTextClass}>Email</span>
                                    <input name="email" type="email" className={`mt-1 ${fieldClass}`} />
                                    {errors.email && <span className={errorClass}>{errors.email}</span>}
                                </label>
                                <label className={labelClass}>
                                    <span className={labelTextClass}>Role</span>
                                    <span className={`mt-1 ${selectWrapClass}`}>
                                        <select
                                            name="role"
                                            defaultValue="member"
                                            className={`${selectClass} col-span-full row-start-1 mt-0`}
                                        >
                                            <option value="member">Member</option>
                                            <option value="admin">Admin</option>
                                        </select>
                                        <SelectChevron />
                                    </span>
                                    {errors.role && <span className={errorClass}>{errors.role}</span>}
                                </label>
                                <div className="flex justify-end gap-2">
                                    <button
                                        type="button"
                                        onClick={() => dialog.current?.close()}
                                        className={compactSecondaryButtonClass}
                                    >
                                        Cancel
                                    </button>
                                    <button type="submit" disabled={processing} className={compactPrimaryButtonClass}>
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

function TwoFactorMark({ enabled }: { enabled: boolean }) {
    const label = enabled ? 'Two-factor authentication on' : 'Two-factor authentication off';
    return (
        <Tip label={label}>
            <span role="img" aria-label={label} className="inline-flex">
                {enabled ? (
                    <LockClosedIcon
                        aria-hidden="true"
                        className={`${iconClass} fill-stone-500 dark:fill-stone-400`}
                    />
                ) : (
                    <LockOpenIcon
                        aria-hidden="true"
                        className={`${iconClass} fill-stone-400 dark:fill-stone-500`}
                    />
                )}
            </span>
        </Tip>
    );
}

Members.layout = (page: ReactNode) => pageLayout(page);
