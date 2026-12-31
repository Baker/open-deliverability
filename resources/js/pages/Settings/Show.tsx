import { Form, Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';
import { displayName } from '../../displayName';

type ScopeGroup = { id: number; name: string };
type ScopeIP = { id: number; label: string; address: string };
type ScopeDomain = { id: number; label: string; domain: string };

type Props = {
    listing_alert_emails: boolean;
    listing_alert_scope: 'all' | 'selected';
    listing_alert_scope_group_ids: number[];
    listing_alert_scope_monitored_ip_ids: number[];
    listing_alert_scope_monitored_domain_ids: number[];
    groups: ScopeGroup[];
    monitored_ips: ScopeIP[];
    monitored_domains: ScopeDomain[];
    can_manage: boolean;
};

export default function Show({
    listing_alert_emails,
    listing_alert_scope,
    listing_alert_scope_group_ids,
    listing_alert_scope_monitored_ip_ids,
    listing_alert_scope_monitored_domain_ids,
    groups,
    monitored_ips,
    monitored_domains,
    can_manage,
}: Props) {
    const [scopeMode, setScopeMode] = useState(listing_alert_scope);
    const selectedGroupIDs = new Set(listing_alert_scope_group_ids);
    const selectedIPIDs = new Set(listing_alert_scope_monitored_ip_ids);
    const selectedDomainIDs = new Set(listing_alert_scope_monitored_domain_ids);

    const readScopeLabel = listing_alert_scope === 'all' ? 'All monitors' : 'Only chosen monitors and groups';

    return (
        <div className="space-y-8">
            <div>
                <p className="text-sm">
                    <Link
                        href="/dashboard"
                        className="text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200"
                    >
                        Dashboard
                    </Link>
                </p>
                <h1 className="mt-3 font-serif text-3xl tracking-tight">Settings</h1>
                <p className="mt-2 max-w-xl text-sm leading-6 text-stone-600 dark:text-stone-400">
                    Control how this team hears about blocklist changes. Listing alerts go to every member on the team.
                </p>
            </div>

            <section className="max-w-xl rounded-lg border border-stone-200 bg-white p-6 dark:border-stone-800 dark:bg-stone-900">
                <h2 className="font-medium text-stone-900 dark:text-stone-100">Listing alerts</h2>
                <p className="mt-2 text-sm leading-6 text-stone-600 dark:text-stone-400">
                    When something changes on one of this team&apos;s monitored targets, we send a digest of new
                    listings and confirmed delists for this team.
                </p>

                {can_manage ? (
                    <Form action="/settings" method="post" className="mt-6 space-y-6">
                        {({ errors, processing }) => {
                            const saveError =
                                errors.listing_alert_emails ??
                                (typeof errors.error === 'string' ? errors.error : undefined);

                            return (
                                <>
                                    {saveError && (
                                        <p className="text-sm text-red-700 dark:text-red-300" role="alert">
                                            {saveError}
                                        </p>
                                    )}
                                    <input type="hidden" name="listing_alert_emails" value="false" />
                                    <label className="flex items-start gap-3 text-sm">
                                        <input
                                            type="checkbox"
                                            name="listing_alert_emails"
                                            value="true"
                                            defaultChecked={listing_alert_emails}
                                            aria-invalid={saveError ? true : undefined}
                                            className="mt-1 size-4 rounded border-stone-300 dark:border-stone-600"
                                        />
                                        <span>
                                            <span className="font-medium text-stone-800 dark:text-stone-200">
                                                Email listing and delist alerts
                                            </span>
                                            <span className="mt-1 block text-stone-600 dark:text-stone-400">
                                                Turn this off when you do not want digest emails for new blocklist
                                                events.
                                            </span>
                                        </span>
                                    </label>

                                    <fieldset className="space-y-3 text-sm">
                                        <legend className="font-medium text-stone-800 dark:text-stone-200">
                                            Send alerts for
                                        </legend>
                                        <label className="flex items-start gap-3">
                                            <input
                                                type="radio"
                                                name="listing_alert_scope"
                                                value="all"
                                                checked={scopeMode === 'all'}
                                                onChange={() => setScopeMode('all')}
                                                className="mt-1"
                                            />
                                            <span>
                                                <span className="font-medium text-stone-800 dark:text-stone-200">
                                                    All monitors
                                                </span>
                                                <span className="mt-1 block text-stone-600 dark:text-stone-400">
                                                    Every IP and domain on this team, including new ones you add later.
                                                </span>
                                            </span>
                                        </label>
                                        <label className="flex items-start gap-3">
                                            <input
                                                type="radio"
                                                name="listing_alert_scope"
                                                value="selected"
                                                checked={scopeMode === 'selected'}
                                                onChange={() => setScopeMode('selected')}
                                                className="mt-1"
                                            />
                                            <span>
                                                <span className="font-medium text-stone-800 dark:text-stone-200">
                                                    Only these monitors and groups
                                                </span>
                                                <span className="mt-1 block text-stone-600 dark:text-stone-400">
                                                    Pick groups and/or individual monitors. Events for everything else
                                                    are ignored (they will not be emailed later). With nothing selected,
                                                    no listing alerts are sent while this mode is on.
                                                </span>
                                            </span>
                                        </label>
                                    </fieldset>

                                    {scopeMode === 'selected' && (
                                        <div className="space-y-5 border-t border-stone-200 pt-5 dark:border-stone-800">
                                            <p className="text-sm text-stone-600 dark:text-stone-400">
                                                Monitors in a selected group, including ones added later, are included.
                                            </p>
                                            <ScopeChecklist
                                                title="Groups"
                                                empty="No groups yet. Create a group from the Groups page to include whole pools."
                                                items={groups.map((group) => ({
                                                    id: group.id,
                                                    label: displayName(group.name),
                                                    checked: selectedGroupIDs.has(group.id),
                                                    name: 'listing_alert_scope_group_id[]',
                                                }))}
                                            />
                                            <ScopeChecklist
                                                title="IP monitors"
                                                empty="No IP monitors on this team."
                                                items={monitored_ips.map((ip) => ({
                                                    id: ip.id,
                                                    label: ip.label
                                                        ? `${displayName(ip.label)} (${ip.address})`
                                                        : ip.address,
                                                    checked: selectedIPIDs.has(ip.id),
                                                    name: 'listing_alert_scope_monitored_ip_id[]',
                                                }))}
                                            />
                                            <ScopeChecklist
                                                title="Domain monitors"
                                                empty="No domain monitors on this team."
                                                items={monitored_domains.map((domain) => ({
                                                    id: domain.id,
                                                    label: domain.label
                                                        ? `${displayName(domain.label)} (${domain.domain})`
                                                        : domain.domain,
                                                    checked: selectedDomainIDs.has(domain.id),
                                                    name: 'listing_alert_scope_monitored_domain_id[]',
                                                }))}
                                            />
                                        </div>
                                    )}

                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="rounded-md bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300"
                                    >
                                        {processing ? 'Saving…' : 'Save'}
                                    </button>
                                </>
                            );
                        }}
                    </Form>
                ) : (
                    <>
                        <div className="mt-4 space-y-2 text-sm text-stone-600 dark:text-stone-400">
                            <p>
                                {listing_alert_emails
                                    ? 'Listing alert emails are on for this team.'
                                    : 'Listing alert emails are off for this team.'}
                            </p>
                            <p>
                                Send alerts for:{' '}
                                <span className="text-stone-800 dark:text-stone-200">{readScopeLabel}</span>
                            </p>
                        </div>
                        <p className="mt-2 text-sm text-stone-500 dark:text-stone-500">
                            Only team owners and admins can change this setting.
                        </p>
                    </>
                )}
            </section>
        </div>
    );
}

function ScopeChecklist({
    title,
    empty,
    items,
}: {
    title: string;
    empty: string;
    items: { id: number; label: string; checked: boolean; name: string }[];
}) {
    return (
        <fieldset className="text-sm">
            <legend className="font-medium text-stone-800 dark:text-stone-200">{title}</legend>
            {items.length === 0 ? (
                <p className="mt-2 text-stone-600 dark:text-stone-400">{empty}</p>
            ) : (
                <ul className="mt-2 max-h-40 space-y-1 overflow-y-auto">
                    {items.map((item) => (
                        <li key={item.id}>
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    name={item.name}
                                    value={item.id}
                                    defaultChecked={item.checked}
                                    className="size-4 rounded border-stone-300 dark:border-stone-600"
                                />
                                {item.label}
                            </label>
                        </li>
                    ))}
                </ul>
            )}
        </fieldset>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);
