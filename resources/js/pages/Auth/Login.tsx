import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Field from '../../components/Field';
import { pageLayout } from '../../components/Layout';
import { pageTitleClass, primaryButtonClass } from '../../ui';

export default function Login() {
    return (
        <div className="mx-auto flex max-w-sm flex-col gap-8">
            <h1 className={pageTitleClass}>Log in</h1>
            <Form action="/login" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" name="email" type="email" error={errors.email} />
                        <Field label="Password" name="password" type="password" error={errors.password} />
                        <p className="text-base text-stone-600 sm:text-sm dark:text-stone-400">
                            <Link href="/forgot-password" className="underline">
                                Forgot password?
                            </Link>
                        </p>
                        <label className="flex items-center gap-2 text-base text-stone-600 sm:text-sm dark:text-stone-400">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>
                        <button type="submit" disabled={processing} className={`w-fit ${primaryButtonClass}`}>
                            Log in
                        </button>
                    </>
                )}
            </Form>
        </div>
    );
}

Login.layout = (page: ReactNode) => pageLayout(page);
