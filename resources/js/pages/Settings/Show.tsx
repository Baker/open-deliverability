import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { pageLayout } from '../../components/Layout';

type Props = {
    listing_alert_emails: boolean;
    can_manage: boolean;
};

type PageFlash = { toast?: string };

export default function Show({ listing_alert_emails, can_manage }: Props) {
    const flash = usePage().flash as PageFlash | undefined;
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;

    return (
        <div className="space-y-8">
            {toast && (
                <p role="status" className="sr-only">
                    {toast}
                </p>
            )}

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
                    Every 30 minutes, one digest email summarizes new listings and confirmed delists for this team.
                </p>

                {can_manage ? (
                    <Form action="/settings" method="post" className="mt-6 space-y-4">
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
                                    <label className="flex items-start gap-3 text-sm">
                                        <input type="hidden" name="listing_alert_emails" value="false" />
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
                        <p className="mt-4 text-sm text-stone-600 dark:text-stone-400">
                            {listing_alert_emails
                                ? 'Listing alert emails are on for this team.'
                                : 'Listing alert emails are off for this team.'}
                        </p>
                        <p className="mt-2 text-sm text-stone-500 dark:text-stone-500">
                            Only team owners and admins can change this setting.
                        </p>
                    </>
                )}
            </section>
        </div>
    );
}

Show.layout = (page: ReactNode) => pageLayout(page);
