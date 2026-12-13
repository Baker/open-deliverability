import { useState, type CSSProperties } from 'react';

export function Time({ value, prefix }: { value: string; prefix?: string }) {
    const full = formatWhen(value);
    const relative = formatRelative(value);
    const { tip, show, hide } = useTimeTip();
    if (!relative) return null;
    const label = prefix ? `${prefix} ${relative}` : relative;

    return (
        <span onMouseEnter={(event) => show(event.currentTarget)} onMouseLeave={hide}>
            {label}
            <TimeTip tip={tip} full={full} />
        </span>
    );
}

export default function TimeCell({ value, prefix, className }: { value: string; prefix?: string; className: string }) {
    const full = formatWhen(value);
    const relative = formatRelative(value);
    const { tip, show, hide } = useTimeTip();
    const label = prefix && relative ? `${prefix} ${relative}` : relative;

    return (
        <td className={className} onMouseEnter={(event) => show(event.currentTarget)} onMouseLeave={hide}>
            {label}
            <TimeTip tip={tip} full={full} />
        </td>
    );
}

function useTimeTip() {
    const [tip, setTip] = useState<{ x: number; y: number } | null>(null);
    const show = (target: HTMLElement) => {
        const rect = target.getBoundingClientRect();
        const gap = 8;
        const height = 36;
        const width = 240;
        const below = rect.bottom + gap;
        const y = below + height > window.innerHeight && rect.top > height + gap ? rect.top - gap - height : below;
        const x = Math.max(gap, Math.min(rect.left, window.innerWidth - width - gap));
        setTip({ x, y });
    };
    const hide = () => setTip(null);
    return { tip, show, hide };
}

function TimeTip({ tip, full }: { tip: { x: number; y: number } | null; full: string }) {
    if (!tip || !full) return null;
    return (
        <span
            role="tooltip"
            style={{ '--tip-x': `${tip.x}px`, '--tip-y': `${tip.y}px` } as CSSProperties}
            className="pointer-events-none fixed top-(--tip-y) left-(--tip-x) z-20 rounded-md bg-stone-900 px-2.5 py-1.5 whitespace-nowrap text-white shadow-lg dark:bg-stone-100 dark:text-stone-900 dark:shadow-none"
        >
            {full}
        </span>
    );
}

function formatWhen(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '';
    return date.toLocaleString();
}

function formatRelative(value: string): string {
    const date = new Date(value);
    const time = date.getTime();
    if (Number.isNaN(time)) return '';
    const elapsed = time - Date.now();
    const abs = Math.abs(elapsed);
    const format = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });
    const minute = 60 * 1000;
    const hour = 60 * minute;
    const day = 24 * hour;
    if (abs < minute) return format.format(signedRound(elapsed, 1000), 'second');
    if (abs < hour) return format.format(signedRound(elapsed, minute), 'minute');
    if (abs < day) return format.format(signedRound(elapsed, hour), 'hour');

    const days = calendarDays(date);
    if (Math.abs(days) < 30) return format.format(days, 'day');
    const months = calendarMonths(date, elapsed < 0);
    // A 30-day span inside one month is still that many days. 0 months formats as "this month".
    if (months === 0) return format.format(days, 'day');
    if (Math.abs(months) < 12) return format.format(months, 'month');
    return format.format(signedRound(months, 12), 'year');
}

// Math.round(-1.5) is -1, so a past hour and a half would read as one hour.
function signedRound(elapsed: number, ms: number): number {
    const amount = Math.round(Math.abs(elapsed) / ms);
    return elapsed < 0 ? -amount : amount;
}

function calendarDays(date: Date): number {
    const start = new Date(date.getFullYear(), date.getMonth(), date.getDate());
    const today = new Date();
    const end = new Date(today.getFullYear(), today.getMonth(), today.getDate());
    return Math.round((start.getTime() - end.getTime()) / (24 * 60 * 60 * 1000));
}

function calendarMonths(date: Date, past: boolean): number {
    const today = new Date();
    let months = (date.getFullYear() - today.getFullYear()) * 12 + (date.getMonth() - today.getMonth());
    if (past && date.getDate() > today.getDate()) months += 1;
    if (!past && date.getDate() < today.getDate()) months -= 1;
    return months;
}
