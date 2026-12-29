// @vitest-environment happy-dom

import { act, type ReactNode } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import Blocklists from './Admin/Blocklists';
import SeedInboxes from './Admin/SeedInboxes';
import Dashboard from './Dashboard';
import GroupShow from './Groups/Show';
import ImportDialog from '../components/ImportDialog';
import MonitorImport from './Monitors/Import';
import ImportDropzone from '../components/ImportDropzone';
import MonitorShow from './Monitors/Show';
import SeedList from './Seeds/List';

let root: Root;
let host: HTMLDivElement;

beforeEach(() => {
    localStorage.clear();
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
    has_query_zone: false,
    query_label: '',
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

    it('focuses both charts on the list chosen from its row', () => {
        const quiet = {
            at: '2026-12-12T04:00:00Z',
            queries: 8,
            errors: 0,
            average_ms: 12,
            duration_ms: 96,
        };
        render(
            <Blocklists
                ipv4={[{ ...list, id: 4, name: '0spam', zone: 'bl.0spam.org', queries: 8, average_ms: 12 }]}
                ipv6={[]}
                domains={[]}
                problems={[]}
                trends={{
                    day: [
                        {
                            at: '2026-12-12T04:00:00Z',
                            queries: 20,
                            errors: 2,
                            average_ms: 40,
                            duration_ms: 800,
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
                    ],
                }}
                series={{ day: { '4': { id: 4, name: '0spam', enabled: true, points: [quiet] } } }}
            />,
        );

        const chart = [...host.querySelectorAll('button')].find(
            (item) => item.getAttribute('aria-label') === 'Chart 0spam',
        );
        expect(chart?.getAttribute('aria-pressed')).toBe('false');
        act(() => {
            fire(chart, new MouseEvent('click', { bubbles: true }));
        });
        expect(chart?.getAttribute('aria-pressed')).toBe('true');
        expect(host.textContent).toContain('0spam. Last 24 hours.');
        expect(host.innerHTML).toContain('opacity-25');
        const legend = [...host.querySelectorAll('button')].find((item) => item.textContent?.includes('0spam'));
        expect(legend?.getAttribute('aria-pressed')).toBe('true');

        act(() => {
            fire(chart, new MouseEvent('click', { bubbles: true }));
        });
        expect(chart?.getAttribute('aria-pressed')).toBe('false');
        expect(host.textContent).not.toContain('0spam. Last 24 hours.');
        expect(host.innerHTML).not.toContain('opacity-25');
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

    it('searches and selects several monitors for a group', () => {
        render(
            <GroupShow
                group={{ id: 4, name: 'Warmup', ips: [], domains: [] }}
                available_ips={[
                    { id: 3, label: '', address: '2001:db8::1', last_status: 'unknown' },
                    { id: 8, label: 'edge', address: '203.0.113.10', last_status: 'clean' },
                ]}
                available_domains={[{ id: 6, label: 'Site', domain: 'www.example', last_status: 'clean' }]}
            />,
        );

        const opener = [...host.querySelectorAll('button')].find((button) =>
            button.textContent?.includes('Choose an IP'),
        );
        act(() => {
            fire(opener, new MouseEvent('click', { bubbles: true }));
        });
        expect(host.textContent).toContain('2001:db8::1');
        expect(host.textContent).toContain('203.0.113.10, Edge');

        const search = host.querySelector('input[aria-label="Search"]');
        if (!(search instanceof HTMLInputElement)) throw new Error('missing search');
        const fill = (value: string) => {
            Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(search, value);
            fire(search, new Event('input', { bubbles: true }));
        };
        act(() => {
            fill('edge');
        });
        expect(host.textContent).not.toContain('2001:db8::1');
        expect(host.textContent).toContain('203.0.113.10, Edge');
        act(() => {
            fill('zzz');
        });
        expect(host.textContent).toContain('No matches.');

        act(() => {
            fill('');
        });
        const boxes = [...host.querySelectorAll('input[type="checkbox"]')];
        expect(boxes).toHaveLength(2);
        act(() => {
            boxes.forEach((box) => fire(box, new MouseEvent('click', { bubbles: true })));
        });

        const posted = [...host.querySelectorAll('input[name="monitored_ip_id[]"]')].map((input) =>
            input.getAttribute('value'),
        );
        expect(posted).toEqual(['3', '8']);
        expect(opener?.textContent).toContain('2 selected');
        expect(opener?.getAttribute('aria-expanded')).toBe('true');

        act(() => {
            fire(document, new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        });
        expect(opener?.getAttribute('aria-expanded')).toBe('false');

        act(() => {
            fire(opener, new MouseEvent('click', { bubbles: true }));
        });
        act(() => {
            fire(document.body, new MouseEvent('mousedown', { bubbles: true }));
        });
        expect(opener?.getAttribute('aria-expanded')).toBe('false');

        const remove = [...host.querySelectorAll('button')].find((button) =>
            button.textContent?.includes('2001:db8::1'),
        );
        act(() => {
            fire(remove, new MouseEvent('click', { bubbles: true }));
        });
        expect(
            [...host.querySelectorAll('input[name="monitored_ip_id[]"]')].map((input) => input.getAttribute('value')),
        ).toEqual(['8']);

        const domain = [...host.querySelectorAll('button')].find((button) =>
            button.textContent?.includes('Choose a domain'),
        );
        act(() => {
            fire(domain, new MouseEvent('click', { bubbles: true }));
        });
        expect(host.textContent).toContain('www.example, Site');
        act(() => {
            const box = [...host.querySelectorAll('input[type="checkbox"]')].at(-1);
            fire(box, new MouseEvent('click', { bubbles: true }));
        });
        expect(host.querySelector('input[name="monitored_domain_id[]"]')?.getAttribute('value')).toBe('6');
    });

    it('clears a multi-select after those monitors are added and then removed', () => {
        const ips = [
            { id: 3, label: '', address: '2001:db8::1', last_status: 'unknown' },
            { id: 8, label: 'Edge', address: '203.0.113.10', last_status: 'clean' },
        ];
        const domains = [
            { id: 6, label: 'Site', domain: 'www.example', last_status: 'clean' },
            { id: 9, label: '', domain: 'news.example', last_status: 'listed' },
        ];
        const group = { id: 4, name: 'Warmup', ips: [], domains: [] };
        const button = (label: string) =>
            [...host.querySelectorAll('button')].find((item) => item.textContent?.includes(label));
        const open = (label: string) => {
            act(() => {
                fire(button(label), new MouseEvent('click', { bubbles: true }));
            });
        };
        const posted = (name: string) =>
            [...host.querySelectorAll(`input[name="${name}[]"]`)].map((input) => input.getAttribute('value'));

        render(<GroupShow group={group} available_ips={ips} available_domains={domains} />);
        open('Choose an IP');
        act(() => {
            [...host.querySelectorAll('input[type="checkbox"]')].forEach((box) =>
                fire(box, new MouseEvent('click', { bubbles: true })),
            );
        });
        expect(posted('monitored_ip_id')).toEqual(['3', '8']);
        act(() => {
            fire(document, new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        });
        open('Choose a domain');
        act(() => {
            [...host.querySelectorAll('input[type="checkbox"]')].forEach((box) =>
                fire(box, new MouseEvent('click', { bubbles: true })),
            );
        });
        expect(posted('monitored_domain_id')).toEqual(['6', '9']);

        render(<GroupShow group={{ ...group, ips, domains }} available_ips={[]} available_domains={[]} />);
        expect(host.textContent).toContain('2001:db8::1');
        expect(host.textContent).toContain('www.example');
        expect(posted('monitored_ip_id')).toEqual([]);
        expect(posted('monitored_domain_id')).toEqual([]);

        render(<GroupShow group={group} available_ips={ips} available_domains={domains} />);
        expect(button('Choose an IP')?.textContent).not.toContain('selected');
        expect(button('Choose a domain')?.textContent).not.toContain('selected');
        open('Choose an IP');
        const ipBoxes = [...host.querySelectorAll('input[type="checkbox"]')];
        expect(ipBoxes.map((box) => (box instanceof HTMLInputElement ? box.checked : null))).toEqual([false, false]);
        act(() => {
            fire(document, new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
        });
        open('Choose a domain');
        const domainBoxes = [...host.querySelectorAll('input[type="checkbox"]')];
        expect(domainBoxes.map((box) => (box instanceof HTMLInputElement ? box.checked : null))).toEqual([
            false,
            false,
        ]);
    });

    it('edits a group description and a monitor membership from the pencil', () => {
        render(
            <GroupShow
                group={{ id: 4, name: 'Warmup', description: 'Shared senders', ips: [], domains: [] }}
                available_ips={[]}
                available_domains={[]}
            />,
        );
        const openEdit = () => {
            const edit = [...host.querySelectorAll('button')].find(
                (button) => button.getAttribute('aria-label') === 'Edit',
            );
            act(() => {
                fire(edit, new MouseEvent('click', { bubbles: true }));
            });
            return host.querySelector('dialog[open]');
        };
        const groupDialog = openEdit();
        expect(groupDialog?.textContent).toContain('Edit group');
        const description = groupDialog?.querySelector('textarea');
        if (!(description instanceof HTMLTextAreaElement)) throw new Error('missing description');
        expect(description.value).toBe('Shared senders');
        act(() => {
            Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
                description,
                'Discard me',
            );
            fire(description, new Event('input', { bubbles: true }));
        });
        act(() => {
            fire(
                [...(groupDialog?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Cancel',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        expect(groupDialog?.hasAttribute('open')).toBe(false);
        const reopened = openEdit();
        expect(reopened?.querySelector('textarea')?.value).toBe('Shared senders');

        render(
            <MonitorShow
                kind="ip"
                monitor={{
                    id: 2,
                    label: 'Edge',
                    address: '203.0.113.10',
                    last_status: 'clean',
                    groups: [{ id: 4, name: 'Warmup' }],
                }}
                groups={[
                    { id: 4, name: 'Warmup' },
                    { id: 5, name: 'Reserve' },
                ]}
                checks={[]}
            />,
        );
        const monitorDialog = openEdit();
        expect(monitorDialog?.textContent).toContain('Edit IP');
        const boxes = [...(monitorDialog?.querySelectorAll('input[type="checkbox"]') ?? [])];
        expect(boxes.map((box) => (box instanceof HTMLInputElement ? box.checked : null))).toEqual([true, false]);
        act(() => {
            fire(boxes[1], new MouseEvent('click', { bubbles: true }));
        });
        expect(boxes[1] instanceof HTMLInputElement && boxes[1].checked).toBe(true);
        act(() => {
            fire(
                [...(monitorDialog?.querySelectorAll('button') ?? [])].find(
                    (button) => button.textContent?.trim() === 'Cancel',
                ),
                new MouseEvent('click', { bubbles: true }),
            );
        });
        const membership = openEdit();
        expect(
            [...(membership?.querySelectorAll('input[type="checkbox"]') ?? [])].map((box) =>
                box instanceof HTMLInputElement ? box.checked : null,
            ),
        ).toEqual([true, false]);
        expect(host.textContent).toContain('Check now');
        expect(
            [...host.querySelectorAll('button')].some((button) => button.getAttribute('aria-label') === 'Remove'),
        ).toBe(true);
    });

    it('hides the code column until it is chosen, then keeps that choice', () => {
        const monitor = {
            id: 1,
            label: '',
            address: '203.0.113.10',
            last_status: 'listed' as const,
        };
        const checks = [
            {
                id: 1,
                status: 'listed',
                return_code: '127.0.0.2',
                note: 'black',
                checked_at: '2026-12-09T21:00:01.000Z',
                blocklist: { name: 'ZEN', zone: 'zen.spamhaus.org' },
            },
        ];
        const listings = [
            {
                name: 'ZEN',
                zone: 'zen.spamhaus.org',
                return_code: '127.0.0.2',
                note: 'black',
                started_at: '2026-12-09T20:00:01.000Z',
            },
        ];
        const headers = () => [...host.querySelectorAll('th')].map((cell) => cell.textContent);
        const cells = (text: string) => [...host.querySelectorAll('td')].filter((cell) => cell.textContent === text);

        render(<MonitorShow kind="ip" monitor={monitor} checks={checks} listings={listings} />);
        expect(headers()).not.toContain('Code');
        expect(headers().filter((text) => text === 'Zone')).toHaveLength(2);
        expect(cells('127.0.0.2')).toHaveLength(0);

        const columns = () =>
            [...host.querySelectorAll('button')].find((button) => button.textContent?.trim() === 'Columns');
        act(() => {
            fire(columns(), new MouseEvent('click', { bubbles: true }));
        });
        const box = (label: string) => {
            const row = [...host.querySelectorAll('label')].find((item) => item.textContent?.trim() === label);
            const input = row?.querySelector('input');
            if (!(input instanceof HTMLInputElement)) throw new Error(`missing ${label}`);
            return input;
        };
        expect(box('Code').checked).toBe(false);
        act(() => {
            fire(box('Code'), new MouseEvent('click', { bubbles: true }));
        });
        act(() => {
            fire(box('Zone'), new MouseEvent('click', { bubbles: true }));
        });
        expect(headers().filter((text) => text === 'Code')).toHaveLength(2);
        expect(headers()).not.toContain('Zone');
        expect(cells('127.0.0.2')).toHaveLength(2);
        expect(cells('zen.spamhaus.org')).toHaveLength(0);
        expect(JSON.parse(localStorage.getItem('lookup-columns') ?? 'null')).toEqual(['zone']);

        render(
            <MonitorShow
                kind="domain"
                monitor={{ ...monitor, domain: 'news.example' }}
                checks={checks}
                listings={listings}
            />,
        );
        expect(headers().filter((text) => text === 'Code')).toHaveLength(2);
        expect(headers()).not.toContain('Zone');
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

    it('opens the import dialog and accepts a dropped CSV', () => {
        render(<ImportDialog action="/monitored-ips/import" title="Import IP addresses" />);
        const open = [...host.querySelectorAll('button')].find((button) => button.textContent === 'Import');
        act(() => {
            open?.click();
        });
        expect(host.querySelector('dialog')?.hasAttribute('open')).toBe(true);
        expect(host.textContent).toContain('Drop a CSV here, or choose a file');

        const cancel = [...host.querySelectorAll('button')].find((button) => button.textContent === 'Cancel');
        act(() => {
            cancel?.click();
        });
        expect(host.querySelector('dialog')?.hasAttribute('open')).toBe(false);

        act(() => {
            open?.click();
        });
        const dialog = host.querySelector('dialog');
        act(() => {
            dialog?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
        });

        render(<ImportDropzone action="/monitored-ips/import" />);
        const zone = host.querySelector('label');
        const input = host.querySelector('input[type="file"]') as HTMLInputElement;
        const file = new File(['203.0.113.10\n'], 'ips.csv', { type: 'text/csv' });
        act(() => {
            zone?.dispatchEvent(new Event('dragover', { bubbles: true }));
        });
        act(() => {
            const drop = new Event('drop', { bubbles: true }) as Event & { dataTransfer: { files: File[] } };
            drop.dataTransfer = { files: [file] };
            zone?.dispatchEvent(drop);
        });
        expect(host.textContent).toContain('ips.csv');
        act(() => {
            zone?.dispatchEvent(new Event('dragleave', { bubbles: true }));
        });
        Object.defineProperty(input, 'files', { value: [file], configurable: true });
        act(() => {
            input.dispatchEvent(new Event('change', { bubbles: true }));
        });
        expect(host.textContent).toContain('ips.csv');

        render(
            <MonitorImport
                kind="ip"
                import={{
                    id: 1,
                    filename: 'ips.csv',
                    status: 'running',
                    label: '',
                    ready: 4,
                    processed: 1,
                    imported: 1,
                    skipped: 0,
                }}
                choices={{
                    data: [
                        {
                            source_line: 2,
                            raw_value: '203.0.113.8/30',
                            value: '203.0.113.8/30',
                            label: '',
                            count: 4,
                        },
                    ],
                    current_page: 2,
                    last_page: 2,
                    prev_page_url: '/monitored-ips/imports/1?page=1',
                    next_page_url: null,
                    links: [],
                    total: 2,
                }}
                problems={[]}
                groups={[]}
                back="/monitored-ips"
                history="/imports"
                action="/monitored-ips/imports/1/run"
                review="/monitored-ips/imports/1"
            />,
        );
        expect(host.textContent).toContain('Running');
        expect(host.textContent).toContain('Previous');
    });

    it('selects an import row and edits its group', () => {
        render(
            <MonitorImport
                kind="ip"
                import={{
                    id: 1,
                    filename: 'ips.csv',
                    status: 'draft',
                    label: '',
                    ready: 1,
                    processed: 0,
                    imported: 0,
                    skipped: 0,
                }}
                choices={{
                    data: [
                        {
                            source_line: 2,
                            raw_value: '203.0.113.10',
                            value: '203.0.113.10',
                            label: 'edge',
                            group_id: 4,
                            group_name: 'warmup',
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
                problems={[]}
                groups={[{ id: 4, name: 'warmup' }]}
                back="/monitored-ips"
                history="/imports"
                action="/monitored-ips/imports/1/run"
                review="/monitored-ips/imports/1"
            />,
        );
        const select = host.querySelector('input[aria-label="Select 203.0.113.10"]') as HTMLInputElement;
        act(() => {
            select.click();
        });
        expect(select.checked).toBe(true);
        const edit = [...host.querySelectorAll('button')].find(
            (button) => button.getAttribute('aria-label') === 'Edit 203.0.113.10',
        );
        act(() => {
            edit?.click();
        });
        const editDialog = [...host.querySelectorAll('dialog')].find((dialog) =>
            dialog.textContent?.includes('Edit 203.0.113.10'),
        );
        expect(editDialog?.hasAttribute('open')).toBe(true);
        expect(host.textContent).toContain('Edit 203.0.113.10');
        const group = host.querySelector('select[aria-label="Group"]') as HTMLSelectElement;
        expect(group.value).toBe('4');
        act(() => {
            group.value = 'new';
            group.dispatchEvent(new Event('change', { bubbles: true }));
        });
        expect(host.textContent).toContain('New group');
        const cancel = [...(editDialog?.querySelectorAll('button') ?? [])].find(
            (button) => button.textContent === 'Cancel',
        );
        act(() => {
            cancel?.click();
        });
        expect(editDialog?.hasAttribute('open')).toBe(false);
        act(() => {
            editDialog?.dispatchEvent(new Event('close'));
        });
        expect(
            [...host.querySelectorAll('dialog')].some((dialog) => dialog.textContent?.includes('Edit 203.0.113.10')),
        ).toBe(false);
        act(() => {
            select.click();
        });
        expect(select.checked).toBe(false);
    });
});
