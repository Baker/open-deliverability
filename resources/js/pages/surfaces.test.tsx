import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';

vi.mock('@inertiajs/react', async () => {
    const actual = await vi.importActual<typeof import('@inertiajs/react')>('@inertiajs/react');
    return {
        ...actual,
        usePage: () => ({ props: { errors: {} } }),
    };
});

import SeedInboxes from './Admin/SeedInboxes';
import ConfirmPassword from './Auth/ConfirmPassword';
import ForgotPassword from './Auth/ForgotPassword';
import Login from './Auth/Login';
import Register from './Auth/Register';
import ResetPassword from './Auth/ResetPassword';
import TwoFactorChallenge from './Auth/TwoFactorChallenge';
import Dashboard from './Dashboard';
import VerifyEmail from './Auth/VerifyEmail';
import Security from './User/Security';
import Settings from './User/Settings';
import UserTeams from './User/Teams';
import ErrorPage from './Error';
import Groups from './Groups/Index';
import TeamShow from './Team/Show';
import TeamMembers from './Team/Members';
import TeamAccept from './Team/Accept';
import GroupShow from './Groups/Show';
import MonitorDomains from './Monitors/Domains';
import MonitorImport from './Monitors/Import';
import MonitorImportHistory from './Monitors/ImportHistory';
import MonitorImportUpload from './Monitors/ImportUpload';
import MonitorIPs from './Monitors/IPs';
import MonitorShow from './Monitors/Show';
import { ImportBannerNotice, Pager } from './Monitors/list';
import SeedList from './Seeds/List';
import SeedIndex from './Seeds/Index';
import SeedShow from './Seeds/Show';
import Status from '../components/Status';
import Welcome from './Welcome';

const securityOff = {
    enabled: false,
    setup: null,
    recoveryCodes: null,
    recoveryCodesGeneratedAt: null,
    recoveryCodesFilename: null,
    recoveryCodesRemaining: null,
};

const securityReveal = {
    enabled: true,
    setup: null,
    recoveryCodes: ['aaaa-bbbb', 'cccc-dddd'],
    recoveryCodesGeneratedAt: '2026-12-28T05:00:00Z',
    recoveryCodesFilename: 'open-deliverability-ada@example.com-2026-12-28.txt',
    recoveryCodesRemaining: 2,
};

const securityHidden = {
    enabled: true,
    setup: null,
    recoveryCodes: null,
    recoveryCodesGeneratedAt: '2026-12-28T05:00:00Z',
    recoveryCodesFilename: 'open-deliverability-ada@example.com-2026-12-28.txt',
    recoveryCodesRemaining: 8,
};

describe('pages render their main states', () => {
    it('renders the public and account pages', () => {
        expect(renderToStaticMarkup(<Welcome laravelVersion="0.3.0" />)).toContain('Laravel Go 0.3.0');
        expect(renderToStaticMarkup(<Login />)).toContain('Log in');
        expect(renderToStaticMarkup(<Login />)).toContain('Forgot password?');
        expect(renderToStaticMarkup(<ForgotPassword />)).toContain('Email reset link');
        expect(renderToStaticMarkup(<ResetPassword token="reset-token" email="ada@example.com" />)).toContain(
            'Reset password',
        );
        expect(renderToStaticMarkup(<Register />)).toContain('First name');
        expect(renderToStaticMarkup(<Register />)).toContain('Last name');
        expect(renderToStaticMarkup(<Register />)).toContain('Company name');
        expect(renderToStaticMarkup(<ConfirmPassword />)).toContain('Confirm your password');
        expect(renderToStaticMarkup(<TwoFactorChallenge />)).toContain('Two-factor authentication');
        expect(
            renderToStaticMarkup(<Settings email="ada@example.com" verified first_name="Ada" last_name="Lovelace" />),
        ).toContain('Update name');
        expect(
            renderToStaticMarkup(<Settings email="ada@example.com" verified first_name="Ada" last_name="Lovelace" />),
        ).toContain('>Name</h2>');
        expect(
            renderToStaticMarkup(<Settings email="ada@example.com" verified first_name="Ada" last_name="Lovelace" />),
        ).toContain('>Email</h2>');
        expect(renderToStaticMarkup(<Security {...securityOff} />)).toContain('>Password</h2>');
        expect(
            renderToStaticMarkup(<Settings email="ada@example.com" verified first_name="Ada" last_name="Lovelace" />),
        ).toContain('href="/user/security"');
        expect(renderToStaticMarkup(<Security {...securityOff} />)).toContain('href="/user/settings"');
        expect(
            renderToStaticMarkup(<Settings email="ada@example.com" verified first_name="Ada" last_name="Lovelace" />),
        ).toContain('Update email');
        expect(
            renderToStaticMarkup(
                <Settings email="ada@example.com" verified={false} first_name={null} last_name={null} />,
            ),
        ).toContain('Resend confirmation link');
        expect(renderToStaticMarkup(<VerifyEmail email="ada@example.com" />)).toContain('Confirm your email');
        expect(renderToStaticMarkup(<VerifyEmail email="ada@example.com" />)).toContain(
            'Open it to confirm this address.',
        );
        expect(renderToStaticMarkup(<Security {...securityOff} />)).toContain('Enable two-factor authentication');
        expect(
            renderToStaticMarkup(<Security {...securityOff} setup={{ qrCode: '<svg></svg>', key: 'SETUPKEY' }} />),
        ).toContain('SETUPKEY');
        expect(
            renderToStaticMarkup(<Security {...securityOff} setup={{ qrCode: '<svg></svg>', key: 'SETUPKEY' }} />),
        ).toContain('Cancel setup?');
        expect(renderToStaticMarkup(<Security {...securityReveal} />)).toContain('aaaa-bbbb');
        expect(renderToStaticMarkup(<Security {...securityReveal} />)).toContain('Copy recovery codes');
        expect(renderToStaticMarkup(<Security {...securityReveal} />)).toContain('Download recovery codes');
        expect(renderToStaticMarkup(<Security {...securityReveal} />)).toContain('Disable two-factor authentication?');
        expect(renderToStaticMarkup(<Security {...securityReveal} />)).toContain('Generate new recovery codes?');
        expect(renderToStaticMarkup(<Security {...securityHidden} />)).toContain('8 recovery codes remain.');
        expect(renderToStaticMarkup(<Security {...securityHidden} />)).toContain('Recovery codes last generated');
        expect(renderToStaticMarkup(<Security {...securityHidden} />)).not.toContain('aaaa-bbbb');
        expect(renderToStaticMarkup(<Security {...securityHidden} recoveryCodesRemaining={0} />)).toContain(
            'No recovery codes remain',
        );
        expect(renderToStaticMarkup(<Security {...securityOff} />)).toContain('Update password');
        expect(renderToStaticMarkup(<ErrorPage error={{ status: 404, message: 'Not found' }} />)).toContain(
            'Not found',
        );
        expect(renderToStaticMarkup(<Status value="mystery" />)).toContain('mystery');
    });

    it('renders an empty dashboard and one with listings', () => {
        const counts = { ips: 1, domains: 1, listed_ips: 1, listed_domains: 0 };
        const empty = renderToStaticMarkup(<Dashboard counts={counts} listed={[]} checks={[]} tests={[]} />);
        expect(empty).toContain('Nothing is listed.');
        expect(empty).toContain('No seed tests yet.');

        const filled = renderToStaticMarkup(
            <Dashboard
                counts={counts}
                listed={[
                    { kind: 'ip', id: 1, label: 'Mail', target: '203.0.113.10' },
                    { kind: 'domain', id: 2, label: '', target: 'news.example' },
                ]}
                checks={[]}
                tests={[{ id: 3, subject: '', from_address: 'a@b.c', status: 'open', received_at: '' }]}
            />,
        );
        expect(filled).toContain('/monitored-ips/1');
        expect(filled).toContain('/monitored-domains/2');
        expect(filled).toContain('(no subject)');
    });

    it('renders monitors, seed tests, and the seed list', () => {
        const ips = renderToStaticMarkup(
            <MonitorIPs
                ips={{
                    data: [{ id: 1, label: 'kmta shared', address: '203.0.113.10', last_status: 'clean' }],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    total: 1,
                }}
                import={null}
            />,
        );
        expect(ips).toContain('Kmta shared');
        expect(ips).not.toContain('Kmta Shared');
        expect(ips).toContain('203.0.113.10');
        expect(ips).toContain('Remove 203.0.113.10?');
        const domains = renderToStaticMarkup(
            <MonitorDomains
                domains={{
                    data: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    total: 1,
                }}
                import={null}
            />,
        );
        expect(domains).toContain('Remove news.example?');

        const emptyPage = {
            data: [],
            current_page: 1,
            last_page: 1,
            prev_page_url: null,
            next_page_url: null,
            total: 0,
        };
        expect(renderToStaticMarkup(<MonitorIPs ips={emptyPage} import={null} />)).toContain('No IP addresses yet.');
        expect(renderToStaticMarkup(<MonitorDomains domains={emptyPage} import={null} />)).toContain('No domains yet.');

        const paged = renderToStaticMarkup(
            <MonitorIPs
                ips={{
                    data: [{ id: 1, label: '', address: '203.0.113.10', last_status: 'unknown' }],
                    current_page: 1,
                    last_page: 2,
                    prev_page_url: null,
                    next_page_url: '/monitored-ips?page=2',
                    total: 51,
                }}
                import={{ id: 9, status: 'running', imported: 0, skipped: 0, filename: 'ips.csv' }}
            />,
        );
        expect(paged).toContain('Importing ips.csv.');
        expect(paged).toContain('Dismiss');
        expect(paged).toContain('Next');
        expect(
            renderToStaticMarkup(
                <ImportBannerNotice
                    record={{ id: 3, status: 'draft', imported: 0, skipped: 0, filename: 'ips.csv' }}
                    href="/monitored-ips/imports/3"
                    dismiss="/monitored-ips/imports/3/dismissal"
                />,
            ),
        ).toContain('Review the import of ips.csv.');
        expect(
            renderToStaticMarkup(
                <ImportBannerNotice
                    record={{ id: 3, status: 'failed', imported: 0, skipped: 0, filename: 'ips.csv' }}
                    href="/monitored-ips/imports/3"
                    dismiss="/monitored-ips/imports/3/dismissal"
                />,
            ),
        ).toContain('Import of ips.csv failed.');
        expect(
            renderToStaticMarkup(
                <Pager
                    page={{
                        data: [],
                        current_page: 2,
                        last_page: 2,
                        prev_page_url: '/monitored-ips?page=1',
                        next_page_url: null,
                        total: 51,
                    }}
                />,
            ),
        ).toContain('Previous');

        const upload = renderToStaticMarkup(
            <MonitorImportUpload kind="ip" action="/monitored-ips/import" back="/monitored-ips" history="/imports" />,
        );
        expect(upload).toContain('Import IP addresses');
        expect(upload).toContain('Drop a CSV here, or choose a file');
        expect(upload).toContain('Import history');
        expect(
            renderToStaticMarkup(
                <MonitorImportUpload
                    kind="domain"
                    action="/monitored-domains/import"
                    back="/monitored-domains"
                    history="/imports"
                />,
            ),
        ).toContain('Import domains');

        const history = renderToStaticMarkup(
            <MonitorImportHistory
                imports={{
                    data: [
                        {
                            id: 4,
                            kind: 'ip',
                            filename: 'ips.csv',
                            status: 'completed',
                            imported: 4,
                            skipped: 2,
                            created_at: '2026-12-09T21:00:01.000Z',
                        },
                        {
                            id: 5,
                            kind: 'domain',
                            filename: 'domains.csv',
                            status: 'draft',
                            imported: 0,
                            skipped: 1,
                            created_at: '2026-12-09T21:00:02.000Z',
                        },
                    ],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    total: 2,
                }}
            />,
        );
        expect(history).toContain('Import history');
        expect(history).toContain('ips.csv');
        expect(history).toContain('domains.csv');
        expect(history).toContain('IP addresses');
        expect(history).toContain('Domains');
        expect(history).toContain('Finished');
        expect(history).toContain('aria-label="ips.csv, IP addresses, Finished"');
        expect(history).toContain('aria-label="domains.csv, Domains, Draft"');
        expect(history).toContain('/monitored-ips/imports/4');
        expect(history).toContain('/monitored-domains/imports/5');
        expect(
            renderToStaticMarkup(
                <MonitorImportHistory
                    imports={{
                        data: [],
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                        total: 0,
                    }}
                />,
            ),
        ).toContain('No imports yet.');
        expect(
            renderToStaticMarkup(
                <MonitorImportHistory
                    imports={{
                        data: [],
                        current_page: 2,
                        last_page: 1,
                        prev_page_url: '/imports?page=1',
                        next_page_url: null,
                        total: 3,
                    }}
                />,
            ),
        ).not.toContain('No imports yet.');
        expect(
            renderToStaticMarkup(
                <MonitorImportHistory
                    imports={{
                        data: [
                            {
                                id: 6,
                                kind: 'ip',
                                filename: 'queued.csv',
                                status: 'queued',
                                imported: 0,
                                skipped: 0,
                                created_at: '2026-12-09T21:00:03.000Z',
                            },
                            {
                                id: 7,
                                kind: 'domain',
                                filename: 'running.csv',
                                status: 'running',
                                imported: 1,
                                skipped: 0,
                                created_at: '2026-12-09T21:00:04.000Z',
                            },
                            {
                                id: 8,
                                kind: 'ip',
                                filename: 'failed.csv',
                                status: 'failed',
                                imported: 0,
                                skipped: 1,
                                created_at: '2026-12-09T21:00:05.000Z',
                            },
                            {
                                id: 9,
                                kind: 'other',
                                filename: 'other.csv',
                                status: 'paused',
                                imported: 0,
                                skipped: 0,
                                created_at: '2026-12-09T21:00:06.000Z',
                            },
                        ],
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                        total: 4,
                    }}
                />,
            ),
        ).toContain('Queued');
        expect(
            renderToStaticMarkup(
                <MonitorImportHistory
                    imports={{
                        data: [
                            {
                                id: 7,
                                kind: 'domain',
                                filename: 'running.csv',
                                status: 'running',
                                imported: 1,
                                skipped: 0,
                                created_at: '2026-12-09T21:00:04.000Z',
                            },
                        ],
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                        total: 1,
                    }}
                />,
            ),
        ).toContain('Running');

        const review = renderToStaticMarkup(
            <MonitorImport
                kind="ip"
                import={{
                    id: 1,
                    filename: 'ips.csv',
                    status: 'draft',
                    label: '',
                    ready: 4,
                    processed: 0,
                    imported: 0,
                    skipped: 2,
                }}
                choices={{
                    data: [
                        {
                            source_line: 2,
                            raw_value: '203.0.113.8/30',
                            value: '203.0.113.8/30',
                            label: 'edge',
                            group_id: 4,
                            group_name: 'warmup',
                            count: 4,
                        },
                    ],
                    current_page: 1,
                    last_page: 2,
                    prev_page_url: null,
                    next_page_url: '/monitored-ips/imports/1?page=2',
                    links: [],
                    total: 2,
                }}
                problems={[
                    {
                        category: 'invalid_address',
                        label: 'Invalid address',
                        count: 1,
                        rows: [
                            {
                                source_line: 3,
                                raw_value: 'not-an-ip',
                                value: 'not-an-ip',
                                message: 'This is not a valid IP address.',
                                count: 1,
                            },
                        ],
                    },
                ]}
                groups={[{ id: 4, name: 'warmup' }]}
                back="/monitored-ips"
                history="/imports"
                action="/monitored-ips/imports/1/run"
                review="/monitored-ips/imports/1"
            />,
        );
        expect(review).toContain('Review IP addresses');
        expect(review).toContain('203.0.113.8/30');
        expect(review).toContain('Label');
        expect(review).toContain('Group');
        expect(review).toContain('Invalid address');
        expect(review).toContain('Warmup');
        expect(review).toContain('Remove 203.0.113.8/30?');
        expect(
            renderToStaticMarkup(
                <MonitorImport
                    kind="ip"
                    import={{
                        id: 4,
                        filename: 'queued.csv',
                        status: 'queued',
                        label: '',
                        ready: 1,
                        processed: 0,
                        imported: 0,
                        skipped: 1,
                    }}
                    choices={{
                        data: [
                            {
                                source_line: 2,
                                raw_value: '203.0.113.10',
                                value: '203.0.113.10',
                                label: '',
                                count: 1,
                            },
                        ],
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                        links: [],
                        total: 1,
                    }}
                    problems={[
                        {
                            category: 'invalid_address',
                            label: 'Invalid address',
                            count: 1,
                            rows: [
                                {
                                    source_line: 3,
                                    raw_value: 'not-an-ip',
                                    value: 'not-an-ip',
                                    message: 'This is not a valid IP address.',
                                    count: 1,
                                },
                            ],
                        },
                    ]}
                    groups={[]}
                    back="/monitored-ips"
                    history="/imports"
                    action="/monitored-ips/imports/4/run"
                    review="/monitored-ips/imports/4"
                />,
            ),
        ).toContain('Queued');
        expect(
            renderToStaticMarkup(
                <MonitorImport
                    kind="domain"
                    import={{
                        id: 5,
                        filename: 'paused.csv',
                        status: 'paused',
                        label: '',
                        ready: 0,
                        processed: 0,
                        imported: 0,
                        skipped: 0,
                    }}
                    choices={{
                        data: [],
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                        links: [],
                        total: 0,
                    }}
                    problems={[]}
                    groups={[]}
                    back="/monitored-domains"
                    history="/imports"
                    action="/monitored-domains/imports/5/run"
                    review="/monitored-domains/imports/5"
                />,
            ),
        ).toContain('paused');

        const finished = renderToStaticMarkup(
            <MonitorImport
                kind="domain"
                import={{
                    id: 2,
                    filename: 'domains.csv',
                    status: 'completed',
                    label: 'news',
                    ready: 0,
                    processed: 1,
                    imported: 1,
                    skipped: 2,
                    failure: null,
                }}
                choices={{
                    data: [],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    links: [],
                    total: 0,
                }}
                problems={[]}
                groups={[]}
                back="/monitored-domains"
                history="/imports"
                action="/monitored-domains/imports/2/run"
                review="/monitored-domains/imports/2"
            />,
        );
        expect(finished).toContain('Finished');
        expect(finished).toContain('Back to domains');
        expect(finished).toContain('Import history');
        expect(finished).toContain('Nothing left to import.');

        const failed = renderToStaticMarkup(
            <MonitorImport
                kind="ip"
                import={{
                    id: 3,
                    filename: 'ips.csv',
                    status: 'failed',
                    label: '',
                    ready: 2,
                    processed: 1,
                    imported: 1,
                    skipped: 0,
                    failure: 'disk full',
                }}
                choices={{
                    data: [
                        {
                            source_line: 2,
                            raw_value: '203.0.113.10',
                            value: '203.0.113.10',
                            label: '',
                            count: 1,
                        },
                    ],
                    current_page: 1,
                    last_page: 1,
                    prev_page_url: null,
                    next_page_url: null,
                    links: [],
                    total: 1,
                }}
                problems={[
                    {
                        category: 'unreadable_row',
                        label: 'Unreadable row',
                        count: 2,
                        rows: [
                            {
                                source_line: 4,
                                raw_value: '',
                                value: '',
                                message: 'This row could not be read.',
                                count: 2,
                            },
                        ],
                    },
                ]}
                groups={[]}
                back="/monitored-ips"
                history="/imports"
                action="/monitored-ips/imports/3/run"
                review="/monitored-ips/imports/3"
            />,
        );
        expect(failed).toContain('Failed');
        expect(failed).toContain('disk full');
        expect(failed).toContain('Line 4');
        expect(failed).toContain('· 2');

        const groups = renderToStaticMarkup(
            <Groups
                groups={[{ id: 4, name: 'warmup', description: 'Shared senders', ips_count: 2, domains_count: 1 }]}
            />,
        );
        expect(groups).toContain('Warmup');
        expect(groups).toContain('Shared senders');
        expect(groups).toContain('2 IPs and 1 domain');
        expect(renderToStaticMarkup(<Groups groups={[]} />)).toContain('No groups yet.');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'owner' }} can_manage />),
        ).toContain('Overview');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'owner' }} can_manage />),
        ).toContain('href="/team/members"');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'owner' }} can_manage />),
        ).not.toContain('Create a team');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'owner' }} can_manage />),
        ).not.toContain('Leave team');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[]}
                    can_manage
                />,
            ),
        ).toContain('Invite Member');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[]}
                    can_manage
                />,
            ),
        ).toContain('ada@example.com · Owner');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[]}
                    can_manage
                />,
            ),
        ).toContain('aria-label="Remove Ada - Lovelace"');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[]}
                    can_manage
                />,
            ),
        ).toContain('Remove Ada - Lovelace?');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[]}
                    can_manage
                />,
            ),
        ).toContain('No pending invitations.');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[
                        {
                            id: 9,
                            email: 'pat@example.com',
                            role: 'member',
                            expires_label: 'Expires in 7 days',
                        },
                    ]}
                    can_manage
                />,
            ),
        ).toContain('Cancel invitation for pat@example.com');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[
                        {
                            id: 9,
                            email: 'pat@example.com',
                            role: 'member',
                            expires_label: 'Expires in 7 days',
                        },
                    ]}
                    can_manage
                />,
            ),
        ).toContain('Cancel invitation for pat@example.com?');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'owner' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[
                        {
                            id: 9,
                            email: 'pat@example.com',
                            role: 'member',
                            expires_label: 'Expires in 7 days',
                        },
                    ]}
                    can_manage
                />,
            ),
        ).toContain('Member · Expires in 7 days');
        expect(
            renderToStaticMarkup(
                <TeamMembers
                    team={{ id: 1, name: 'Northwind', role: 'member' }}
                    members={[
                        {
                            id: 1,
                            display_name: 'Ada - Lovelace',
                            email: 'ada@example.com',
                            role: 'owner',
                            two_factor: false,
                        },
                    ]}
                    invitations={[
                        {
                            id: 9,
                            email: 'pat@example.com',
                            role: 'member',
                            expires_label: 'Expires in 7 days',
                        },
                    ]}
                    can_manage={false}
                />,
            ),
        ).not.toContain('Pending invitations');
        expect(
            renderToStaticMarkup(
                <TeamAccept
                    accept_action="/team-invitations/abc"
                    team_name="Northwind"
                    role="member"
                    email="ada@example.com"
                    matches
                />,
            ),
        ).toContain('as Member');
        expect(
            renderToStaticMarkup(
                <TeamAccept
                    accept_action="/team-invitations/abc"
                    team_name="Northwind"
                    role="member"
                    email="ada@example.com"
                    matches={false}
                />,
            ),
        ).toContain('Sign in as ada@example.com to accept this invitation.');
        expect(renderToStaticMarkup(<TeamShow team={null} can_manage={false} />)).toContain('You are not on a team.');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'member' }} can_manage={false} />),
        ).toContain('href="/team/members"');
        expect(
            renderToStaticMarkup(<TeamShow team={{ id: 1, name: 'Northwind', role: 'member' }} can_manage={false} />),
        ).not.toContain('Save name');
        expect(
            renderToStaticMarkup(
                <UserTeams teams={[{ id: 2, name: 'Contoso', role: 'member', current: false }]} invitations={[]} />,
            ),
        ).toContain('Member');
        expect(
            renderToStaticMarkup(
                <UserTeams teams={[{ id: 2, name: 'Contoso', role: 'member', current: false }]} invitations={[]} />,
            ),
        ).not.toContain('· Current');
        expect(
            renderToStaticMarkup(
                <UserTeams
                    teams={[{ id: 1, name: 'Northwind', role: 'owner', current: true }]}
                    invitations={[{ id: 9, team_name: 'Contoso', role: 'member' }]}
                />,
            ),
        ).toContain('Northwind');
        expect(
            renderToStaticMarkup(
                <UserTeams
                    teams={[{ id: 1, name: 'Northwind', role: 'owner', current: true }]}
                    invitations={[{ id: 9, team_name: 'Contoso', role: 'member' }]}
                />,
            ),
        ).toContain('Leave Northwind');
        expect(
            renderToStaticMarkup(
                <UserTeams
                    teams={[{ id: 1, name: 'Northwind', role: 'owner', current: true }]}
                    invitations={[{ id: 9, team_name: 'Contoso', role: 'member' }]}
                />,
            ),
        ).toContain('Leave Northwind?');
        expect(
            renderToStaticMarkup(
                <UserTeams
                    teams={[{ id: 1, name: 'Northwind', role: 'owner', current: true }]}
                    invitations={[{ id: 9, team_name: 'Contoso', role: 'member' }]}
                />,
            ),
        ).toContain('You will lose access to Northwind&#x27;s monitors, groups, and seed addresses.');
        expect(
            renderToStaticMarkup(
                <UserTeams
                    teams={[{ id: 1, name: 'Northwind', role: 'owner', current: true }]}
                    invitations={[{ id: 9, team_name: 'Contoso', role: 'member' }]}
                />,
            ),
        ).toContain('href="/user/invitations/9"');
        expect(renderToStaticMarkup(<UserTeams teams={[]} invitations={[]} />)).toContain('You are not on a team.');
        expect(renderToStaticMarkup(<UserTeams teams={[]} invitations={[]} />)).toContain('No pending invitations.');

        const group = renderToStaticMarkup(
            <GroupShow
                group={{
                    id: 4,
                    name: 'Warmup',
                    description: 'Shared senders',
                    ips: [{ id: 1, label: 'Edge', address: '203.0.113.10', last_status: 'clean' }],
                    domains: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                }}
                available_ips={[{ id: 3, label: '', address: '2001:db8::1', last_status: 'unknown' }]}
                available_domains={[{ id: 6, label: 'Site', domain: 'www.example', last_status: 'clean' }]}
            />,
        );
        expect(group).toContain('203.0.113.10');
        expect(group).toContain('Shared senders');
        expect(group).toContain('aria-label="Edit"');
        expect(group).toContain('news.example');
        expect(group).toContain('Choose an IP');
        expect(group).toContain('Choose a domain');
        expect(group).toContain('Remove 203.0.113.10?');

        const emptyGroup = renderToStaticMarkup(
            <GroupShow
                group={{
                    id: 5,
                    name: 'Empty',
                    ips: [],
                    domains: [{ id: 2, label: '', domain: 'news.example', last_status: 'listed' }],
                }}
                available_ips={[]}
                available_domains={[]}
            />,
        );
        expect(emptyGroup).toContain('No IP addresses in this group.');
        expect(emptyGroup).toContain('Add IP addresses on');
        expect(emptyGroup).toContain('Every monitored domain is in this group.');
        expect(emptyGroup).toContain('/monitored-ips');
        expect(emptyGroup).toContain('/monitored-domains');

        const seedPaginator = {
            data: [
                {
                    id: 1,
                    subject: '',
                    from_address: 'a@b.c',
                    status: 'complete',
                    received_at: '',
                    placements_count: 2,
                },
            ],
            current_page: 1,
            last_page: 1,
            prev_page_url: null,
            next_page_url: null,
            total: 1,
        };
        const tests = renderToStaticMarkup(<SeedIndex tests={seedPaginator} />);
        expect(tests).toContain('(no subject)');
        expect(
            renderToStaticMarkup(
                <SeedIndex
                    tests={{ ...seedPaginator, data: [], total: 0, prev_page_url: null, next_page_url: null }}
                />,
            ),
        ).toContain('Inbound Parse');

        const list = renderToStaticMarkup(
            <SeedList
                triggers={[{ id: 1, address: 'one@seed.test' }]}
                panel={[{ provider: 'gmail', address: 'box@gmail.com' }]}
                can_rotate
            />,
        );
        expect(list).toContain('Rotate these addresses?');
        expect(list).toContain('box@gmail.com');
        expect(renderToStaticMarkup(<SeedList triggers={[]} panel={[]} can_rotate={false} />)).toContain(
            'No seed inboxes are connected yet.',
        );
    });

    it('renders a seed test and a domain monitor', () => {
        const show = renderToStaticMarkup(
            <SeedShow
                test={{
                    id: 1,
                    subject: 'Hello',
                    from_address: 'a@b.c',
                    message_id: '<m>',
                    status: 'complete',
                    received_at: '',
                    text_preview: 'body',
                    headers: { Subject: ['Hello'] },
                    authentication_results: {
                        spf: { result: 'pass' },
                        dkim: { valid: false },
                        dmarc: {},
                    },
                }}
                placements={[
                    {
                        id: 4,
                        provider: 'gmail',
                        address: 'box@gmail.com',
                        status: 'inbox',
                        folder: null,
                        headers: null,
                        metadata: { size: 12, flags: ['Seen'], internal_date: '2026-12-09T21:00:01.000Z' },
                        checked_at: null,
                    },
                    {
                        id: 5,
                        provider: 'outlook',
                        address: 'box@outlook.com',
                        status: 'pending',
                        folder: 'Inbox',
                        headers: { From: ['a@b.c'] },
                        metadata: null,
                        checked_at: null,
                    },
                ]}
            />,
        );
        expect(show).toContain('pass');
        expect(show).toContain('fail');
        expect(show).toContain('Not seen yet');
        expect(show).toContain('12 bytes');
        expect(show).toContain('Subject: Hello');

        const monitor = renderToStaticMarkup(
            <MonitorShow
                kind="domain"
                monitor={{
                    id: 2,
                    label: 'News',
                    domain: 'news.example',
                    last_status: 'listed',
                    groups: [{ id: 4, name: 'Warmup' }],
                }}
                groups={[{ id: 4, name: 'Warmup' }]}
                checks={[
                    {
                        id: 1,
                        status: 'listed',
                        return_code: '127.0.0.2',
                        note: 'black',
                        checked_at: '2026-12-09T21:00:01.000Z',
                        blocklist: {
                            name: 'DBL',
                            zone: 'dbl.spamhaus.org',
                            delist_url: 'https://example.test/?q={target}',
                        },
                    },
                ]}
                listings={[
                    {
                        name: 'DBL',
                        zone: 'dbl.spamhaus.org',
                        return_code: '127.0.0.2',
                        note: 'black',
                        started_at: '2026-12-09T20:00:01.000Z',
                        ended_at: '2026-12-09T21:00:01.000Z',
                    },
                    {
                        name: 'SURBL',
                        zone: 'multi.surbl.org',
                        delist_url: 'https://example.test/{target}',
                        started_at: '2026-12-09T18:00:01.000Z',
                    },
                ]}
            />,
        );
        expect(monitor).toContain('news.example');
        expect(monitor).toContain('aria-label="Edit"');
        expect(monitor).toContain('aria-label="Remove"');
        expect(monitor).toContain('Warmup');
        expect(monitor).toContain('still listed');
        expect(monitor).toContain('until');
        expect(monitor).toContain('https://example.test/?q=news.example');
        expect(monitor).toContain('https://example.test/news.example');
    });

    it('renders seed inboxes with and without rows', () => {
        const html = renderToStaticMarkup(
            <SeedInboxes
                inboxes={[
                    {
                        id: 1,
                        provider: 'gmail',
                        address: 'box@gmail.com',
                        host: 'imap.gmail.com',
                        port: 993,
                        encryption: 'tls',
                        username: 'box',
                        active: true,
                    },
                ]}
            />,
        );
        expect(html).toContain('box@gmail.com');
        expect(html).toContain('Test connection');
        expect(renderToStaticMarkup(<SeedInboxes inboxes={[]} />)).toContain('No seed inboxes yet.');
    });
});
