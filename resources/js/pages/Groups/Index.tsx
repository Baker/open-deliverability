import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { displayName } from '../../displayName';

import { pageLayout } from '../../components/Layout';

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
        <div className="space-y-8">
            <div>
                <h1 className="font-serif text-3xl">Groups</h1>
                <p className="mt-2 text-sm text-stone-600 dark:text-stone-400">
                    Named sets of the IP addresses and domains this team monitors.
                </p>
            </div>

            <Form
                action="/groups"
                method="post"
                resetOnSuccess
                className="rounded-lg border border-stone-200 bg-white p-4 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5"
            >
                {({ errors, processing }) => (
                    <div className="flex flex-col gap-3">
                        <label className="block text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">Name</span>
                            <input
                                name="name"
                                aria-invalid={errors.name ? true : undefined}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                            />
                            {errors.name && (
                                <span className="mt-1 block text-sm text-red-700 dark:text-red-300">{errors.name}</span>
                            )}
                        </label>
                        <label className="block text-sm">
                            <span className="font-medium text-stone-700 dark:text-stone-300">Description</span>
                            <textarea
                                name="description"
                                rows={3}
                                aria-invalid={errors.description ? true : undefined}
                                className="mt-1 w-full rounded-md border border-stone-300 bg-white px-3 py-2 dark:border-stone-700 dark:bg-stone-950"
                            />
                            {errors.description && (
                                <span className="mt-1 block text-sm text-red-700 dark:text-red-300">
                                    {errors.description}
                                </span>
                            )}
                        </label>
                        <div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-stone-900 px-4 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                            >
                                Create group
                            </button>
                        </div>
                    </div>
                )}
            </Form>

            <ul className="divide-y divide-stone-200 rounded-lg border border-stone-200 bg-white dark:divide-stone-800 dark:border-stone-800 dark:bg-stone-900 dark:inset-ring dark:inset-ring-white/5">
                {groups.length === 0 && (
                    <li className="px-4 py-6 text-sm text-stone-500 dark:text-stone-400">No groups yet.</li>
                )}
                {groups.map((group) => (
                    <li key={group.id} className="flex items-center justify-between gap-4 px-4 py-3">
                        <div>
                            <Link href={`/groups/${group.id}`} className="font-medium hover:underline">
                                {displayName(group.name)}
                            </Link>
                            {group.description && (
                                <p className="line-clamp-2 text-sm whitespace-pre-wrap text-stone-600 dark:text-stone-400">
                                    {group.description}
                                </p>
                            )}
                            <p className="text-sm text-stone-500 dark:text-stone-400">{membership(group)}</p>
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
