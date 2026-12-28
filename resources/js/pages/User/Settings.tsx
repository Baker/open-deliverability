import { Form } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import UserSettingsLayout, { UserSettingsSection } from '../../components/UserSettingsLayout';
import { leadClass, panelClass, primaryButtonClass, secondaryButtonClass } from '../../ui';

type Props = {
    email: string;
    verified: boolean;
    first_name: string | null;
    last_name: string | null;
};

export default function Settings({ email, verified, first_name, last_name }: Props) {
    return (
        <UserSettingsLayout current="settings" title="Settings">
            <UserSettingsSection title="Name">
                <Form action="/user/profile" method="post" className="flex max-w-sm flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <Field
                                label="First name"
                                name="first_name"
                                defaultValue={first_name ?? ''}
                                error={errors.first_name}
                            />
                            <Field
                                label="Last name"
                                name="last_name"
                                defaultValue={last_name ?? ''}
                                error={errors.last_name}
                            />
                            <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                                Update name
                            </button>
                        </>
                    )}
                </Form>
            </UserSettingsSection>

            <UserSettingsSection title="Email" spaced>
                {!verified && (
                    <div className={`${panelClass} flex flex-col gap-4`}>
                        <p className={leadClass}>
                            Confirm {email} from the link we sent. Until then this address stays unverified.
                        </p>
                        <Form action="/email/verification-notification" method="post">
                            {({ processing }) => (
                                <button type="submit" disabled={processing} className={`w-fit ${secondaryButtonClass}`}>
                                    Resend confirmation link
                                </button>
                            )}
                        </Form>
                    </div>
                )}

                <Form action="/user/email" method="post" className="flex max-w-sm flex-col gap-4">
                    {({ errors, processing }) => (
                        <>
                            <Field label="Email" name="email" type="email" defaultValue={email} error={errors.email} />
                            <Field
                                label="Current password"
                                name="current_password"
                                type="password"
                                error={errors.current_password}
                            />
                            <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                                Update email
                            </button>
                        </>
                    )}
                </Form>
            </UserSettingsSection>
        </UserSettingsLayout>
    );
}

Settings.layout = (page: ReactNode) => pageLayout(page);
