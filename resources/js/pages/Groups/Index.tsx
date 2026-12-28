import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { displayName } from '../../displayName';

import { pageLayout } from '../../components/Layout';
import {
    emptyClass,
    errorClass,
    fieldClass,
    labelClass,
    labelTextClass,
    leadClass,
    listClass,
    listRowClass,
    mutedClass,
    pageClass,
    pageHeaderClass,
    pageTitleClass,
    primaryButtonClass,
} from '../../ui';

type Group = {
    id: number;
    name: string;
    description?: string | null;
    ips_count: number;
    domains_count: number;
};

type Props = { groups: Group[] };

export default function Index({ groups }: Props) {
    return (
        <div className={pageClass}>
            <div className={pageHeaderClass}>
                <h1 className={pageTitleClass}>Groups</h1>
                <p className={leadClass}>Named sets of the IP addresses and domains this team monitors.</p>
            </div>

            <Form action="/groups" method="post" resetOnSuccess className="flex max-w-xl flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Name</span>
                            <input
                                name="name"
                                aria-invalid={errors.name ? true : undefined}
                                className={`mt-1 ${fieldClass}`}
                            />
                            {errors.name && <span className={errorClass}>{errors.name}</span>}
                        </label>
                        <label className={labelClass}>
                            <span className={labelTextClass}>Description</span>
                            <textarea
                                name="description"
                                rows={3}
                                aria-invalid={errors.description ? true : undefined}
                                className={`mt-1 ${fieldClass}`}
                            />
                            {errors.description && <span className={errorClass}>{errors.description}</span>}
                        </label>
                        <div>
                            <button type="submit" disabled={processing} className={primaryButtonClass}>
                                Create group
                            </button>
                        </div>
                    </>
                )}
            </Form>

            <ul className={listClass}>
                {groups.length === 0 && <li className={emptyClass}>No groups yet.</li>}
                {groups.map((group) => (
                    <li key={group.id} className={listRowClass}>
                        <div className="flex flex-col gap-1">
                            <Link href={`/groups/${group.id}`} className="font-medium hover:underline">
                                {displayName(group.name)}
                            </Link>
                            {group.description && (
                                <p className="line-clamp-2 text-base whitespace-pre-wrap text-stone-600 sm:text-sm dark:text-stone-400">
                                    {group.description}
                                </p>
                            )}
                            <p className={mutedClass}>{membership(group)}</p>
                        </div>
                    </li>
                ))}
            </ul>
        </div>
    );
}

Index.layout = (page: ReactNode) => pageLayout(page);

function membership(group: Group): string {
    return `${counted(group.ips_count, 'IP')} and ${counted(group.domains_count, 'domain')}`;
}

function counted(count: number, noun: string): string {
    return `${count} ${noun}${count === 1 ? '' : 's'}`;
}
