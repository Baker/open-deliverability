import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';

import Show from './Show';

type Props = Parameters<typeof Show>[0];

const base: Props = {
    listing_alert_emails: true,
    listing_alert_scope: 'all',
    listing_alert_scope_group_ids: [] as number[],
    listing_alert_scope_monitored_ip_ids: [] as number[],
    listing_alert_scope_monitored_domain_ids: [] as number[],
    groups: [] as { id: number; name: string }[],
    monitored_ips: [] as { id: number; label: string; address: string }[],
    monitored_domains: [] as { id: number; label: string; domain: string }[],
    can_manage: true,
};

function page(overrides: Partial<Props> = {}) {
    return renderToStaticMarkup(<Show {...base} {...overrides} />);
}

describe('settings listing alerts', () => {
    it('lets owners edit the toggle, scope radios, and save', () => {
        const html = page();

        expect(html).toContain('Email listing and delist alerts');
        expect(html).toContain('value="all"');
        expect(html).toContain('All monitors');
        expect(html).toContain('Only these monitors and groups');
        expect(html).toContain('action="/settings"');
        expect(html).toContain('>Save<');
    });

    it('shows scope pickers in selected mode with empty-team copy', () => {
        const html = page({
            listing_alert_scope: 'selected',
            groups: [{ id: 2, name: 'pool' }],
            listing_alert_scope_group_ids: [2],
            monitored_ips: [{ id: 5, label: 'mail', address: '203.0.113.10' }],
            monitored_domains: [],
        });

        expect(html).toContain('Groups');
        expect(html).toContain('Pool');
        expect(html).toContain('name="listing_alert_scope_group_id[]"');
        expect(html).toContain('value="2"');
        expect(html).toContain('Mail (203.0.113.10)');
        expect(html).toContain('No domain monitors on this team.');
    });

    it('describes read-only scope for members', () => {
        const html = page({
            can_manage: false,
            listing_alert_emails: false,
            listing_alert_scope: 'selected',
        });

        expect(html).toContain('Listing alert emails are off for this team.');
        expect(html).toContain('Only chosen monitors and groups');
        expect(html).toContain('Only team owners and admins can change this setting.');
        expect(html).not.toContain('action="/settings"');
    });
});
