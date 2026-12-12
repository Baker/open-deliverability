// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import Blocklists from './Admin/Blocklists';
import SeedInboxes from './Admin/SeedInboxes';
import Dashboard from './Dashboard';
import MonitorShow from './Monitors/Show';
import SeedList from './Seeds/List';

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
    HTMLDialogElement.prototype.showModal = function showModal() {
        this.setAttribute('open', '');
    };
    HTMLDialogElement.prototype.close = function close() {
        this.removeAttribute('open');
    };
    host = document.createElement('div');
    document.body.appendChild(host);
    root = createRoot(host);
});

afterEach(() => {
    act(() => root.unmount());
    host.remove();
});

function render(node: ReactNode) {
    act(() => {
        root.render(node);
    });
}

function fire(target: EventTarget | null | undefined, event: Event) {
    if (!target) return;
    void target.dispatchEvent(event);
}

const list = {
    id: 1,
    name: 'Spamhaus ZEN',
    zone: 'zen.spamhaus.org',
    kind: 'ipv4',
    enabled: true,
    query_zone: '',
    delist_url: '',
    queries: 10,
    errors: 0,
    average_ms: 4,
};

describe('row actions', () => {
    it('opens the blocklist dialogs and filters the rows', () => {
        render(
            <Blocklists
                ipv4={[list, { ...list, id: 2, name: 'PSBL', zone: 'psbl.surriel.com', enabled: false }]}
                ipv6={[]}
                domains={[]}
                problems={[
                    {
                        checked_at: '2026-12-09T21:00:01.000Z',
                        name: 'Spamhaus ZEN',
                        zone: 'zen.spamhaus.org',
                        target: '203.0.113.10',
                        duration_ms: 1200,
                        status: 'error',
                        error: 'timed out',
                    },
                ]}
            />,
        );

        const click = (label: string) => {
            const button = [...host.querySelectorAll('button')].find(
                (item) => item.getAttribute('aria-label') === label || item.textContent?.trim() === label,
            );
            if (!button) throw new Error(`missing ${label}`);
            act(() => {
                fire(button, new MouseEvent('click', { bubbles: true }));
            });
        };

        click('Add a list');
        const add = host.querySelector('dialog[open]');
        expect(add?.textContent).toContain('Add a list');
        act(() => {
            fire(add?.querySelector('form'), new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
            fire(
                [...(add?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Add list',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
            fire(
                [...(add?.querySelectorAll('button') ?? [])].find((button) => button.textContent?.trim() === 'Cancel'),
                new MouseEvent('click', { bubbles: true }),
            );
            fire(add, new MouseEvent('click', { bubbles: true }));
        });

        click('Edit');
        const edit = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Edit Spamhaus ZEN?'),
        );
        act(() => {
            fire(edit, new MouseEvent('click', { bubbles: true }));
        });
        expect(edit?.hasAttribute('open')).toBe(false);
        act(() => {
            fire(edit?.querySelector('form'), new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
            fire(
                [...(edit?.querySelectorAll('button') ?? [])].find((button) => button.textContent?.trim() === 'Cancel'),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        click('Save');
        click('Remove');
        const remove = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Remove Spamhaus ZEN?'),
        );
        act(() => {
            fire(remove, new MouseEvent('click', { bubbles: true }));
            fire(
                [...(remove?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Remove',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        click('Disable');
        const disable = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Disable Spamhaus ZEN?'),
        );
        act(() => {
            fire(disable, new MouseEvent('click', { bubbles: true }));
            fire(
                [...(disable?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Disable',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });

        const filter = host.querySelector('input[aria-label="Filter lists"]') as HTMLInputElement;
        act(() => {
            // React replaces the value setter, so the prototype setter is what updates the DOM.
            // eslint-disable-next-line @typescript-eslint/unbound-method
            const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
            if (setter) Reflect.apply(setter, filter, ['no-such-list']);
            fire(filter, new Event('input', { bubbles: true }));
        });
        expect(host.textContent).toContain('No lists match.');
        act(() => {
            fire(
                [...host.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Failing'),
                new MouseEvent('click', { bubbles: true }),
            );
        });
    });

    it('focuses one blocklist from the chart legend', () => {
        render(
            <Blocklists
                ipv4={[]}
                ipv6={[]}
                domains={[]}
                problems={[]}
                trends={{
                    day: [
                        {
                            at: '2026-12-12T04:00:00Z',
                            queries: 12,
                            errors: 1,
                            average_ms: 40,
                            duration_ms: 480,
                        },
                    ],
                }}
                standouts={{
                    day: [
                        {
                            id: 9,
                            name: 'URIBL',
                            enabled: true,
                            points: [
                                {
                                    at: '2026-12-12T04:00:00Z',
                                    queries: 8,
                                    errors: 8,
                                    average_ms: 200,
                                    duration_ms: 1600,
                                },
                            ],
                        },
                        {
                            id: 10,
                            name: 'Polspam',
                            enabled: true,
                            points: [
                                {
                                    at: '2026-12-12T04:00:00Z',
                                    queries: 8,
                                    errors: 0,
                                    average_ms: 273,
                                    duration_ms: 2184,
                                },
                            ],
                        },
                    ],
                }}
            />,
        );

        const button = (name: string) =>
            [...host.querySelectorAll('button')].find((item) => item.textContent?.includes(name));
        const uribl = button('URIBL');
        expect(uribl?.getAttribute('aria-pressed')).toBe('false');
        act(() => {
            fire(uribl, new MouseEvent('click', { bubbles: true }));
        });
        expect(uribl?.getAttribute('aria-pressed')).toBe('true');
        expect(host.textContent).toContain('URIBL. Last 24 hours.');
        expect(host.innerHTML).toContain('opacity-25');
        act(() => {
            fire(uribl, new MouseEvent('click', { bubbles: true }));
        });
        expect(uribl?.getAttribute('aria-pressed')).toBe('false');
        expect(host.innerHTML).not.toContain('opacity-25');
    });

    it('scrubs the lookup chart across a gap and changes the range', () => {
        const first = '2026-12-12T15:00:00.000Z';
        const weekAt = '2026-12-08T12:00:00.000Z';
        const point = (at: string, queries: number, errors: number, average: number) => ({
            at,
            queries,
            errors,
            average_ms: average,
            duration_ms: average * queries,
        });
        render(
            <Blocklists
                ipv4={[]}
                ipv6={[{ ...list, id: 6, name: 'IPv6 DNSBL', zone: 'v6.example', kind: 'ipv6' }]}
                domains={[]}
                problems={[]}
                trends={{
                    day: [
                        point(first, 3, 1, 40),
                        point('2026-12-12T16:00:00.000Z', 10, 0, 80),
                        point('2026-12-12T17:00:00.000Z', 0, 0, 0),
                        point('not-a-date', 4, 0, 20),
                    ],
                    week: [point(weekAt, 4, 1, 30)],
                }}
                standouts={{
                    day: [
                        {
                            id: 9,
                            name: 'URIBL',
                            enabled: true,
                            points: [
                                point(first, 3, 1, 40),
                                point('2026-12-12T16:00:00.000Z', 8, 0, 80),
                                point('2026-12-12T17:00:00.000Z', 0, 0, 0),
                                point('not-a-date', 4, 1, 20),
                            ],
                        },
                        {
                            id: 11,
                            name: 'Quiet',
                            enabled: true,
                            points: [point(first, 0, 0, 0)],
                        },
                    ],
                }}
            />,
        );

        expect(host.textContent).toContain('IPv6 DNSBL');
        expect(host.textContent).toContain('No lookups');
        expect(host.innerHTML).toContain(' L');

        const button = (name: string) =>
            [...host.querySelectorAll('button')].find(
                (item) => item.textContent?.trim() === name || item.textContent?.includes(name),
            );
        act(() => {
            fire(button('URIBL'), new MouseEvent('click', { bubbles: true }));
        });
        act(() => {
            fire(button('All lists'), new MouseEvent('click', { bubbles: true }));
        });
        expect(button('URIBL')?.getAttribute('aria-pressed')).toBe('false');
        expect(button('All lists')?.getAttribute('aria-pressed')).toBe('true');

        const chart = host.querySelector('[aria-label="Latency and error rate"]');
        const plot = chart?.querySelector('.touch-none');
        if (plot) {
            plot.getBoundingClientRect = () =>
                ({
                    x: 0,
                    y: 0,
                    left: 0,
                    top: 0,
                    right: 200,
                    bottom: 144,
                    width: 200,
                    height: 144,
                    toJSON() {
                        return {};
                    },
                }) as DOMRect;
        }
        const move = (clientX: number) => {
            act(() => {
                fire(plot, new PointerEvent('pointermove', { bubbles: true, clientX, clientY: 10 }));
            });
        };
        move(0);
        expect(host.textContent).toContain(new Date(first).toLocaleString());
        expect(host.textContent).toContain('33.3%');
        move(133);
        expect(host.textContent).toContain('No lookups');
        const press = (key: string) => {
            act(() => {
                fire(chart, new KeyboardEvent('keydown', { key, bubbles: true }));
            });
        };
        press('End');
        expect(host.textContent).not.toContain(new Date(first).toLocaleString());
        press('Home');
        expect(host.textContent).toContain(new Date(first).toLocaleString());
        press('ArrowRight');
        press('ArrowLeft');
        act(() => {
            fire(chart, new PointerEvent('pointerout', { bubbles: true }));
        });
        expect(host.textContent).toContain('Last 24 hours.');

        act(() => {
            fire(button('Week'), new MouseEvent('click', { bubbles: true }));
        });
        expect(host.textContent).toContain('Last 7 days.');
        expect(host.textContent).toContain(
            new Date(weekAt).toLocaleString(undefined, { month: 'short', day: 'numeric' }),
        );

        act(() => {
            fire(button('30 days'), new MouseEvent('click', { bubbles: true }));
        });
        expect(host.textContent).toContain('No lookups in this period.');
        press('Home');
        expect(host.textContent).toContain('No lookups in this period.');
    });

    it('filters to failing lists from the failing count', () => {
        render(
            <Blocklists
                ipv4={[list, { ...list, id: 2, name: 'URIBL', zone: 'multi.uribl.com', queries: 10, errors: 8 }]}
                ipv6={[]}
                domains={[]}
                problems={[]}
            />,
        );

        const stat = host.querySelector('button[aria-controls="blocklists"]');
        expect(stat?.textContent).toContain('Failing lists');
        expect(stat?.textContent).toContain('1');
        expect(stat?.getAttribute('aria-pressed')).toBe('false');
        expect(host.textContent).toContain('Spamhaus ZEN');

        act(() => {
            fire(stat, new MouseEvent('click', { bubbles: true }));
        });

        expect(stat?.getAttribute('aria-pressed')).toBe('true');
        expect(host.textContent).toContain('URIBL');
        expect(host.textContent).not.toContain('Spamhaus ZEN');
        expect(
            [...host.querySelectorAll('button')]
                .find((button) => button.textContent?.trim() === 'Failing')
                ?.getAttribute('aria-pressed'),
        ).toBe('true');

        act(() => {
            fire(stat, new MouseEvent('click', { bubbles: true }));
        });

        expect(stat?.getAttribute('aria-pressed')).toBe('false');
        expect(host.textContent).toContain('Spamhaus ZEN');
    });

    it('rotates seed addresses, edits an inbox preset, and shows the check tooltip', () => {
        render(<SeedList triggers={[{ id: 1, address: 'one@seed.test' }]} panel={[]} can_rotate />);
        const rotate = [...host.querySelectorAll('button')].find(
            (button) => button.textContent?.trim() === 'Rotate addresses',
        );
        act(() => {
            fire(rotate, new MouseEvent('click', { bubbles: true }));
        });
        const dialog = host.querySelector('dialog[open]');
        act(() => {
            fire(dialog, new MouseEvent('click', { bubbles: true }));
        });
        const cancel = [...host.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Cancel');
        act(() => {
            fire(cancel, new MouseEvent('click', { bubbles: true }));
        });

        render(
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
        const provider = host.querySelector('select[name="provider"]') as HTMLSelectElement;
        act(() => {
            provider.value = 'imap';
            fire(provider, new Event('change', { bubbles: true }));
        });
        expect(provider.value).toBe('imap');

        render(
            <MonitorShow
                kind="ip"
                monitor={{ id: 1, label: '', address: '203.0.113.10', last_status: 'clean' }}
                checks={[
                    {
                        id: 1,
                        status: 'clean',
                        return_code: null,
                        checked_at: '2026-12-09T21:00:01.000Z',
                        blocklist: { name: 'ZEN', zone: 'zen.spamhaus.org' },
                    },
                    {
                        id: 2,
                        status: 'clean',
                        return_code: null,
                        checked_at: '2026-12-09T20:00:01.000Z',
                        blocklist: { name: 'PSBL', zone: 'psbl.surriel.com' },
                    },
                ]}
                listings={[]}
            />,
        );
        const status = host.querySelector('.relative') as HTMLElement;
        act(() => {
            fire(status, new MouseEvent('mouseover', { bubbles: true }));
        });
        act(() => {
            fire(status, new MouseEvent('mouseout', { bubbles: true }));
        });
        expect(host.textContent).toContain('Last checked');
    });

    it('shows the full listing time when the relative time is hovered', () => {
        const started = '2026-12-11T21:45:08.000Z';
        const full = new Date(started).toLocaleString();
        render(
            <MonitorShow
                kind="domain"
                monitor={{ id: 1, label: '', domain: 'klaviyomail.com', last_status: 'listed' }}
                checks={[
                    {
                        id: 1,
                        status: 'listed',
                        return_code: '127.0.0.2',
                        checked_at: started,
                        blocklist: { name: 'Hostkarma domain', zone: 'hostkarma.junkemailfilter.com' },
                    },
                ]}
                listings={[
                    {
                        name: 'Hostkarma domain',
                        zone: 'hostkarma.junkemailfilter.com',
                        return_code: '127.0.0.2',
                        note: 'blacklist',
                        started_at: started,
                    },
                ]}
            />,
        );

        const from = [...host.querySelectorAll('td')].find(
            (cell) => cell.textContent?.includes('ago') || cell.textContent?.includes('yesterday'),
        );
        expect(from?.textContent).not.toContain(full);
        act(() => {
            fire(from, new MouseEvent('mouseover', { bubbles: true }));
        });
        expect(from?.textContent).toContain(full);
        expect(from?.querySelector('[role="tooltip"]')).toBeTruthy();
    });

    it('shows the full dashboard check time when the relative time is hovered', () => {
        const checkedAt = '2026-12-12T17:30:06.000Z';
        const full = new Date(checkedAt).toLocaleString();
        render(
            <Dashboard
                counts={{ ips: 1, domains: 1, listed_ips: 1, listed_domains: 0 }}
                listed={[]}
                checks={[
                    {
                        target: '203.0.113.10',
                        href: '/monitored-ips/2',
                        listed: 3,
                        total: 17,
                        status: 'listed',
                        checked_at: checkedAt,
                    },
                ]}
                tests={[]}
            />,
        );

        const checked = [...host.querySelectorAll('td')].find(
            (cell) => cell.textContent?.includes('ago') || cell.textContent?.includes('yesterday'),
        );
        expect(checked?.textContent).not.toContain(full);
        act(() => {
            fire(checked, new MouseEvent('mouseover', { bubbles: true }));
        });
        expect(checked?.textContent).toContain(full);
        expect(checked?.querySelector('[role="tooltip"]')).toBeTruthy();
    });
});
