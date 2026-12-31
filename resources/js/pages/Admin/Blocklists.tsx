import { Form } from '@inertiajs/react';
import {
    useEffect,
    useId,
    useRef,
    useState,
    type CSSProperties,
    type KeyboardEvent,
    type PointerEvent,
    type ReactNode,
    type RefObject,
} from 'react';

import ConfirmDelete from '../../components/ConfirmDelete';
import { zoneHealthHelp, zoneHealthStaleHelp, zoneHealthSummaryParts } from './zoneHealth';
import ConfirmSubmit from '../../components/ConfirmSubmit';
import { pageLayout } from '../../components/Layout';
import TimeCell from '../../components/TimeCell';
import Tip, { iconButtonClass } from '../../components/Tip';

type List = {
    id: number;
    name: string;
    zone: string;
    kind: string;
    enabled: boolean;
    test_target: string;
    zone_health_status: string;
    zone_health_reason: string;
    zone_health_tested_at: string | null;
    zone_health_skipped: boolean;
    zone_health_key_required?: boolean;
    has_query_zone: boolean;
    query_label: string;
    delist_url: string;
    queries: number;
    errors: number;
    average_ms: number;
};

type Problem = {
    checked_at: string;
    name: string;
    zone: string;
    target: string;
    duration_ms: number;
    status: string;
    error: string;
};

type Range = 'day' | 'week' | 'month';

type Point = {
    at: string;
    queries: number;
    errors: number;
    average_ms: number;
    duration_ms: number;
};

type Activity = {
    queries: number;
    errors: number;
    average_ms: number;
};

type Standout = {
    id: number;
    name: string;
    enabled?: boolean;
    points: Point[];
};

type Trends = Partial<Record<Range, Point[]>>;
type ActivityByList = Partial<Record<Range, Record<string, Activity>>>;
type Standouts = Partial<Record<Range, Standout[]>>;
type Series = Partial<Record<Range, Record<string, Standout>>>;

const seriesPalette = [
    { stroke: 'stroke-red-700 dark:stroke-red-400', dot: 'bg-red-700 dark:bg-red-400' },
    { stroke: 'stroke-amber-600 dark:stroke-amber-400', dot: 'bg-amber-600 dark:bg-amber-400' },
    { stroke: 'stroke-sky-700 dark:stroke-sky-400', dot: 'bg-sky-700 dark:bg-sky-400' },
    { stroke: 'stroke-emerald-700 dark:stroke-emerald-400', dot: 'bg-emerald-700 dark:bg-emerald-400' },
    { stroke: 'stroke-violet-700 dark:stroke-violet-400', dot: 'bg-violet-700 dark:bg-violet-400' },
    { stroke: 'stroke-orange-700 dark:stroke-orange-400', dot: 'bg-orange-700 dark:bg-orange-400' },
    { stroke: 'stroke-pink-700 dark:stroke-pink-400', dot: 'bg-pink-700 dark:bg-pink-400' },
    { stroke: 'stroke-teal-700 dark:stroke-teal-400', dot: 'bg-teal-700 dark:bg-teal-400' },
] as const;

const ranges: { value: Range; label: string; caption: string }[] = [
    { value: 'day', label: 'Day', caption: 'Last 24 hours.' },
    { value: 'week', label: 'Week', caption: 'Last 7 days.' },
    { value: 'month', label: '30 days', caption: 'Last 30 days.' },
];

const fieldClass =
    'w-full rounded-md bg-white px-3 py-2 text-base ring-1 ring-stone-950/10 outline-none focus-visible:-outline-offset-1 focus-visible:outline-2 focus-visible:outline-blue-500 sm:text-sm dark:bg-stone-950 dark:ring-white/10';

const primaryButton =
    'rounded-md bg-stone-900 px-3 py-2 text-sm text-white hover:bg-stone-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300';

const secondaryButton =
    'relative rounded-md px-3 py-1 text-sm text-stone-800 ring-1 ring-stone-950/10 hover:bg-stone-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-200 dark:ring-white/10 dark:hover:bg-stone-800';

export type FilterStatus = 'all' | 'enabled' | 'disabled' | 'failing';

const statuses: { value: FilterStatus; label: string }[] = [
    { value: 'all', label: 'All' },
    { value: 'enabled', label: 'Enabled' },
    { value: 'disabled', label: 'Disabled' },
    { value: 'failing', label: 'Failing' },
];

export function listMatches(list: List, query: string, status: FilterStatus): boolean {
    const needle = query.trim().toLowerCase();
    if (needle) {
        const haystack = [list.name, list.zone, list.delist_url].join('\n').toLowerCase();
        if (!haystack.includes(needle)) return false;
    }
    if (status === 'enabled') return list.enabled;
    if (status === 'disabled') return !list.enabled;
    if (status === 'failing') return hasIssue(list);
    return true;
}

export default function Blocklists({
    ipv4,
    ipv6,
    domains,
    problems,
    trends,
    activity,
    standouts,
    series,
}: {
    ipv4: List[];
    ipv6: List[];
    domains: List[];
    problems: Problem[];
    trends?: Trends;
    activity?: ActivityByList;
    standouts?: Standouts;
    series?: Series;
}) {
    const [query, setQuery] = useState('');
    const [status, setStatus] = useState<FilterStatus>('all');
    const [range, setRange] = useState<Range>('day');
    const [index, setIndex] = useState<number | null>(null);
    const [focusId, setFocusId] = useState<number | null>(null);
    const listsRef = useRef<HTMLDivElement>(null);
    const chartsRef = useRef<HTMLElement>(null);
    const catalog = [...ipv4, ...ipv6, ...domains];
    const filtering = query.trim() !== '' || status !== 'all';
    const view = (lists: List[]) => lists.map((list) => viewOf(list, range, activity));
    const ipv4Lists = view(ipv4).filter((list) => listMatches(list, query, status));
    const ipv6Lists = view(ipv6).filter((list) => listMatches(list, query, status));
    const domainLists = view(domains).filter((list) => listMatches(list, query, status));
    const needle = query.trim().toLowerCase();
    const shownProblems = needle
        ? problems.filter((row) => `${row.name} ${row.zone} ${row.target} ${row.error}`.toLowerCase().includes(needle))
        : problems;
    const points = trends?.[range] ?? [];
    const summary = summarize(points);
    const cursor = index != null ? points[index] : undefined;
    const failing = [...ipv4, ...ipv6, ...domains].filter((list) =>
        isFailing(list, statsFor(list, range, activity)),
    ).length;
    const caption = ranges.find((item) => item.value === range)?.caption ?? 'Last 24 hours.';
    const focusChart = (id: number) => {
        const next = focusId === id ? null : id;
        setFocusId(next);
        setIndex(null);
        if (next != null) chartsRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    };

    return (
        <div className="flex flex-col gap-10">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0">
                    <h1 className="font-serif text-3xl tracking-tight text-balance">Blocklists</h1>
                    <p className="mt-2 max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        These lists apply to every account. A disabled list is left out of the next check.
                    </p>
                </div>
                <AddList />
            </div>

            <section ref={chartsRef} className="flex scroll-mt-6 flex-col gap-6">
                <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
                    <div className="min-w-0">
                        <h2 className="font-serif text-2xl tracking-tight text-balance">Lookup health</h2>
                        <p className="mt-2 max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                            Latency is the average lookup time. The error rate counts lookups that failed. A list gets
                            its own line when 30% of its lookups failed, or when it takes at least twice as long as the
                            fleet. A disabled list stays off the chart. List totals use the same range.
                        </p>
                    </div>
                    <RangeControl
                        range={range}
                        onChange={(next) => {
                            setRange(next);
                            setIndex(null);
                        }}
                    />
                </div>
                <Stats
                    lookups={summary.queries}
                    rate={summary.rate}
                    latency={summary.queries > 0 ? `${summary.average} ms` : '—'}
                    failing={failing}
                    failingSelected={status === 'failing'}
                    onFailing={() => {
                        setStatus((current) => (current === 'failing' ? 'all' : 'failing'));
                        listsRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
                    }}
                />
                <Charts
                    points={points}
                    standouts={standouts?.[range] ?? []}
                    series={series?.[range]}
                    catalog={catalog}
                    range={range}
                    index={index}
                    focusId={focusId}
                    caption={caption}
                    cursor={cursor}
                    summary={summary}
                    onIndex={setIndex}
                    onFocus={setFocusId}
                />
            </section>

            <div id="blocklists" ref={listsRef} className="flex scroll-mt-6 flex-col gap-8">
                <ListFilter query={query} status={status} onQuery={setQuery} onStatus={setStatus} />
                {ipv4Lists.length > 0 || !filtering ? (
                    <ListGroup
                        title="IPv4 lists"
                        lists={ipv4Lists}
                        filtered={filtering}
                        focusId={focusId}
                        onChart={focusChart}
                    />
                ) : null}
                {ipv6Lists.length > 0 || !filtering ? (
                    <ListGroup
                        title="IPv6 lists"
                        lists={ipv6Lists}
                        filtered={filtering}
                        focusId={focusId}
                        onChart={focusChart}
                    />
                ) : null}
                {domainLists.length > 0 || !filtering ? (
                    <ListGroup
                        title="Domain lists"
                        lists={domainLists}
                        filtered={filtering}
                        focusId={focusId}
                        onChart={focusChart}
                    />
                ) : null}
                {filtering && ipv4Lists.length === 0 && ipv6Lists.length === 0 && domainLists.length === 0 && (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No lists match.
                    </p>
                )}
            </div>

            <section className="flex flex-col gap-4">
                <div className="flex flex-col gap-2">
                    <h2 className="font-serif text-2xl tracking-tight text-balance">Recent problems</h2>
                    <p className="max-w-[56ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        Errors, and lookups that took at least a second.
                    </p>
                </div>
                {problems.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No errors or slow lookups yet.
                    </p>
                ) : shownProblems.length === 0 ? (
                    <p className="text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                        No problems match.
                    </p>
                ) : (
                    <ProblemTable rows={shownProblems} />
                )}
            </section>
        </div>
    );
}

function RangeControl({ range, onChange }: { range: Range; onChange: (range: Range) => void }) {
    return (
        <div className="flex shrink-0 gap-1 overflow-x-auto" role="group" aria-label="Time range">
            {ranges.map((option) => {
                const selected = range === option.value;
                return (
                    <button
                        key={option.value}
                        type="button"
                        aria-pressed={selected}
                        onClick={() => onChange(option.value)}
                        className={
                            selected
                                ? 'relative rounded-md bg-stone-100 px-3 py-1 text-sm text-stone-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:bg-stone-800 dark:text-stone-100'
                                : 'relative rounded-md px-3 py-1 text-sm text-stone-500 hover:bg-stone-100 hover:text-stone-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-400 dark:hover:bg-stone-800 dark:hover:text-stone-100'
                        }
                    >
                        <HitArea />
                        {option.label}
                    </button>
                );
            })}
        </div>
    );
}

function Stats({
    lookups,
    rate,
    latency,
    failing,
    failingSelected,
    onFailing,
}: {
    lookups: number;
    rate: number | null;
    latency: string;
    failing: number;
    failingSelected: boolean;
    onFailing: () => void;
}) {
    const items = [
        { label: 'Lookups', value: lookups.toLocaleString('en-US') },
        { label: 'Error rate', value: formatRate(rate) },
        { label: 'Latency', value: latency },
    ];
    return (
        <div className="@container">
            <div className="grid grid-cols-2 gap-x-6 gap-y-6 @min-[48rem]:grid-cols-4">
                {items.map((item) => (
                    <div key={item.label} className="grid min-w-0 gap-1 py-2">
                        <p className="truncate text-base text-stone-500 sm:text-sm dark:text-stone-400">{item.label}</p>
                        <p className="truncate font-serif text-3xl tabular-nums tracking-tight sm:text-2xl">
                            {item.value}
                        </p>
                    </div>
                ))}
                <button
                    type="button"
                    aria-pressed={failingSelected}
                    aria-controls="blocklists"
                    title="Enabled lists with an error rate of 30% or more."
                    onClick={onFailing}
                    className={
                        failingSelected
                            ? '-mx-3 grid min-w-0 gap-1 rounded-md bg-stone-100 px-3 py-2 text-left focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:bg-stone-800'
                            : '-mx-3 grid min-w-0 gap-1 rounded-md px-3 py-2 text-left hover:bg-stone-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:hover:bg-stone-800'
                    }
                >
                    <span className="block truncate text-base text-stone-500 sm:text-sm dark:text-stone-400">
                        Failing lists
                    </span>
                    <span className="block truncate font-serif text-3xl tabular-nums tracking-tight sm:text-2xl">
                        {failing.toLocaleString('en-US')}
                    </span>
                </button>
            </div>
        </div>
    );
}

function Charts({
    points,
    standouts,
    series,
    catalog,
    range,
    index,
    focusId,
    caption,
    cursor,
    summary,
    onIndex,
    onFocus,
}: {
    points: Point[];
    standouts: Standout[];
    series: Record<string, Standout> | undefined;
    catalog: List[];
    range: Range;
    index: number | null;
    focusId: number | null;
    caption: string;
    cursor: Point | undefined;
    summary: ReturnType<typeof summarize>;
    onIndex: (index: number | null) => void;
    onFocus: (id: number | null) => void;
}) {
    const shown = standouts.filter((item) => item.enabled !== false);
    const focus = focusedSeries(focusId, series, standouts, catalog, points);
    const legend = focus && !shown.some((item) => item.id === focus.id) ? [...shown, focus] : shown;
    const focusedPoint = focus && index != null ? focus.points[index] : undefined;
    const sample = focus ? (focusedPoint ?? null) : (cursor ?? null);
    const windowSummary = focus ? summarize(focus.points) : summary;
    const queries = sample ? sample.queries : windowSummary.queries;
    const latency =
        sample != null
            ? sample.queries > 0
                ? `${sample.average_ms} ms`
                : '—'
            : queries > 0
              ? `${windowSummary.average} ms`
              : '—';
    const rate = sample != null ? rateOf(sample.queries, sample.errors) : windowSummary.rate;
    const when = cursor ? formatBucket(cursor.at) : caption;
    const detail = focus ? `${focus.name}. ${when}` : when;
    const live =
        points.length === 0
            ? 'No lookups in this period.'
            : `${detail} ${queries.toLocaleString('en-US')} lookups, error rate ${formatRate(rate)}, latency ${latency}.`;

    return (
        <div
            className="@container outline-none focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-blue-500"
            role="group"
            tabIndex={0}
            aria-label="Latency and error rate"
            onPointerLeave={() => onIndex(null)}
            onKeyDown={(event) => moveCursor(event, points.length, index, onIndex)}
        >
            <p className="sr-only" aria-live="polite">
                {live}
            </p>
            <div className="grid grid-cols-1 @min-[42rem]:grid-cols-2">
                <div className="pb-8 @min-[42rem]:pr-8 @min-[42rem]:pb-0">
                    <Trend
                        title="Latency"
                        value={latency}
                        when={detail}
                        tone="latency"
                        points={points}
                        lines={standoutLines(
                            legend,
                            (point) => (point.queries > 0 ? point.average_ms : null),
                            focus?.id ?? null,
                        )}
                        range={range}
                        index={index}
                        onIndex={onIndex}
                        read={(point) => (point.queries > 0 ? point.average_ms : null)}
                        floor={50}
                        axis={(max) => `${max.toLocaleString('en-US')} ms`}
                    />
                </div>
                <div className="border-t border-stone-950/10 pt-8 @min-[42rem]:border-t-0 @min-[42rem]:border-l @min-[42rem]:pt-0 @min-[42rem]:pl-8 dark:border-white/10">
                    <Trend
                        title="Error rate"
                        value={formatRate(rate)}
                        when={detail}
                        tone="errors"
                        points={points}
                        lines={standoutLines(
                            legend,
                            (point) => (point.queries > 0 ? (point.errors / point.queries) * 100 : null),
                            focus?.id ?? null,
                        )}
                        range={range}
                        index={index}
                        onIndex={onIndex}
                        read={(point) => (point.queries > 0 ? (point.errors / point.queries) * 100 : null)}
                        floor={5}
                        axis={(max) => `${max}%`}
                    />
                </div>
            </div>
            <SeriesLegend standouts={legend} index={index} focusId={focus?.id ?? null} onFocus={onFocus} />
        </div>
    );
}

type TrendLine = {
    id: number;
    values: Array<number | null>;
    stroke: string;
    dot: string;
    muted: boolean;
};

function focusedSeries(
    id: number | null,
    series: Record<string, Standout> | undefined,
    standouts: Standout[],
    catalog: List[],
    fleet: Point[],
): Standout | null {
    if (id == null) return null;
    const saved = series?.[String(id)];
    if (saved) return saved;
    const drawn = standouts.find((item) => item.id === id);
    if (drawn) return drawn;
    const list = catalog.find((item) => item.id === id);
    if (!list) return null;
    return {
        id: list.id,
        name: list.name,
        enabled: list.enabled,
        points: fleet.map((point) => ({ at: point.at, queries: 0, errors: 0, average_ms: 0, duration_ms: 0 })),
    };
}

function standoutLines(
    standouts: Standout[],
    read: (point: Point) => number | null,
    focusId: number | null,
): TrendLine[] {
    return standouts.map((item, index) => {
        const style = seriesPalette[index % seriesPalette.length];
        return {
            id: item.id,
            values: item.points.map(read),
            stroke: style.stroke,
            dot: style.dot,
            muted: focusId != null && item.id !== focusId,
        };
    });
}

function SeriesLegend({
    standouts,
    index,
    focusId,
    onFocus,
}: {
    standouts: Standout[];
    index: number | null;
    focusId: number | null;
    onFocus: (id: number | null) => void;
}) {
    if (standouts.length === 0) return null;
    return (
        <ul role="list" className="flex flex-wrap gap-x-3 gap-y-2">
            <li>
                <button
                    type="button"
                    aria-pressed={focusId == null}
                    onClick={() => onFocus(null)}
                    className={legendButton(focusId == null)}
                >
                    <HitArea />
                    <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-stone-800 dark:bg-stone-300" />
                    <span>All lists</span>
                </button>
            </li>
            {standouts.map((item, itemIndex) => {
                const selected = focusId === item.id;
                return (
                    <li key={item.id} className="min-w-0">
                        <button
                            type="button"
                            aria-pressed={selected}
                            onClick={() => onFocus(selected ? null : item.id)}
                            className={legendButton(selected)}
                        >
                            <HitArea />
                            <span
                                aria-hidden="true"
                                className={`size-2 shrink-0 rounded-full ${seriesPalette[itemIndex % seriesPalette.length].dot}`}
                            />
                            <span className="min-w-0 truncate">{item.name}</span>
                            <span className="shrink-0 text-stone-500 tabular-nums dark:text-stone-400">
                                {standoutReadout(item.points, index)}
                            </span>
                        </button>
                    </li>
                );
            })}
        </ul>
    );
}

function legendButton(selected: boolean): string {
    return selected
        ? 'relative flex min-w-0 items-center gap-2 rounded-md bg-stone-100 px-2 py-1 text-left text-base text-stone-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 sm:text-sm dark:bg-stone-800 dark:text-stone-200'
        : 'relative flex min-w-0 items-center gap-2 rounded-md px-2 py-1 text-left text-base text-stone-800 hover:bg-stone-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 sm:text-sm dark:text-stone-200 dark:hover:bg-stone-800';
}

function standoutReadout(points: Point[], index: number | null): string {
    const point = index != null ? points[index] : undefined;
    if (point) {
        if (point.queries === 0) return 'No lookups';
        return `${formatRate(rateOf(point.queries, point.errors))} · ${point.average_ms} ms`;
    }
    const summary = summarize(points);
    if (summary.queries === 0) return 'No lookups';
    return `${formatRate(summary.rate)} · ${summary.average} ms`;
}

function Trend({
    title,
    value,
    when,
    tone,
    points,
    lines,
    range,
    index,
    onIndex,
    read,
    floor,
    axis,
}: {
    title: string;
    value: string;
    when: string;
    tone: 'latency' | 'errors';
    points: Point[];
    lines: TrendLine[];
    range: Range;
    index: number | null;
    onIndex: (index: number | null) => void;
    read: (point: Point) => number | null;
    floor: number;
    axis: (max: number) => string;
}) {
    const values = points.map(read);
    const focused = lines.some((line) => line.muted);
    const scaleLines = focused ? lines.filter((line) => !line.muted) : lines;
    const scale = chartScale(values, scaleLines, floor, tone === 'latency' && !focused);
    const ordered = [...lines].sort((a, b) => Number(b.muted) - Number(a.muted));
    const present = scale.present;
    const max = scale.max;
    const stroke = 'stroke-stone-800 dark:stroke-stone-300';
    const fill = 'fill-stone-800/10 dark:fill-stone-300/10';
    const dot = 'bg-stone-800 dark:bg-stone-300';
    const drawn = segments(values, max);
    const start = points[0];
    const end = points[points.length - 1];
    const cursor = index != null ? values[index] : null;

    return (
        <div className="flex flex-col gap-3">
            <div className="flex items-baseline justify-between gap-3">
                <h3 className="min-w-0 truncate text-base font-medium sm:text-sm">{title}</h3>
                <p className="shrink-0 text-base tabular-nums text-stone-900 sm:text-sm dark:text-stone-100">{value}</p>
            </div>
            <p className="text-base text-stone-500 sm:text-sm dark:text-stone-400">{when}</p>
            {present.length === 0 ? (
                <p className="flex h-36 items-center text-base/7 text-pretty text-stone-500 sm:text-sm/6 dark:text-stone-400">
                    No lookups in this period.
                </p>
            ) : (
                <div className="grid grid-cols-[minmax(0,1fr)_4.5rem] gap-3">
                    <div className="flex flex-col gap-2">
                        <div
                            className="relative h-36 touch-none"
                            onPointerMove={(event) => onIndex(cursorIndex(event, points.length))}
                        >
                            <svg
                                viewBox="0 0 100 100"
                                preserveAspectRatio="none"
                                aria-hidden="true"
                                className="size-full"
                            >
                                {[0, 0.5, 1].map((step) => (
                                    <line
                                        key={step}
                                        x1="0"
                                        x2="100"
                                        y1={8 + step * 84}
                                        y2={8 + step * 84}
                                        vectorEffect="non-scaling-stroke"
                                        className="stroke-stone-950/10 dark:stroke-white/15"
                                    />
                                ))}
                                {drawn.map((coords) => (
                                    <path
                                        key={areaPath(coords)}
                                        d={areaPath(coords)}
                                        className={focused ? `${fill} opacity-25` : fill}
                                    />
                                ))}
                                {drawn.map((coords) =>
                                    coords.length > 1 ? (
                                        <path
                                            key={linePath(coords)}
                                            d={linePath(coords)}
                                            fill="none"
                                            vectorEffect="non-scaling-stroke"
                                            className={focused ? `${stroke} stroke-2 opacity-25` : `${stroke} stroke-2`}
                                        />
                                    ) : null,
                                )}
                                {ordered.map((line) =>
                                    segments(line.values, max).map((coords) =>
                                        coords.length > 1 ? (
                                            <path
                                                key={`${line.id}-${linePath(coords)}`}
                                                d={linePath(coords)}
                                                fill="none"
                                                vectorEffect="non-scaling-stroke"
                                                className={
                                                    line.muted
                                                        ? `${line.stroke} stroke-2 opacity-25`
                                                        : `${line.stroke} stroke-2`
                                                }
                                            />
                                        ) : null,
                                    ),
                                )}
                            </svg>
                            {drawn.map((coords) =>
                                coords.length === 1 ? (
                                    <span
                                        key={`${coords[0].x}-${coords[0].y}`}
                                        aria-hidden="true"
                                        style={cursorStyle(coords[0].x, coords[0].y)}
                                        className={`pointer-events-none absolute top-(--cursor-y) left-(--cursor) size-2 -translate-1/2 rounded-full ring-2 ring-stone-50 dark:ring-stone-950 ${dot} ${focused ? 'opacity-25' : ''}`}
                                    />
                                ) : null,
                            )}
                            {index != null && points.length > 0 && (
                                <span
                                    aria-hidden="true"
                                    style={cursorStyle(cursorPercent(index, points.length))}
                                    className="pointer-events-none absolute inset-y-0 left-(--cursor) w-px bg-stone-950/25 dark:bg-stone-100/30"
                                />
                            )}
                            {index != null && cursor != null && (
                                <span
                                    aria-hidden="true"
                                    style={cursorStyle(cursorPercent(index, points.length), plotY(cursor, max))}
                                    className={`pointer-events-none absolute top-(--cursor-y) left-(--cursor) size-2 -translate-1/2 rounded-full ring-2 ring-stone-50 dark:ring-stone-950 ${dot} ${focused ? 'opacity-25' : ''}`}
                                />
                            )}
                            {ordered.map((line) =>
                                segments(line.values, max).map((coords) =>
                                    coords.length === 1 ? (
                                        <span
                                            key={`${line.id}-${coords[0].x}-${coords[0].y}`}
                                            aria-hidden="true"
                                            style={cursorStyle(coords[0].x, coords[0].y)}
                                            className={`pointer-events-none absolute top-(--cursor-y) left-(--cursor) size-2 -translate-1/2 rounded-full ring-2 ring-stone-50 dark:ring-stone-950 ${line.dot} ${line.muted ? 'opacity-25' : ''}`}
                                        />
                                    ) : null,
                                ),
                            )}
                            {index != null &&
                                ordered.map((line) => {
                                    const value = line.values[index];
                                    if (value == null || line.values.length === 0) return null;
                                    return (
                                        <span
                                            key={`hover-${line.id}`}
                                            aria-hidden="true"
                                            style={cursorStyle(
                                                cursorPercent(index, line.values.length),
                                                plotY(value, max),
                                            )}
                                            className={`pointer-events-none absolute top-(--cursor-y) left-(--cursor) size-2 -translate-1/2 rounded-full ring-2 ring-stone-50 dark:ring-stone-950 ${line.dot} ${line.muted ? 'opacity-25' : ''}`}
                                        />
                                    );
                                })}
                        </div>
                        {start && end && (
                            <div className="flex justify-between gap-4">
                                <p className="text-base text-stone-500 tabular-nums sm:text-sm dark:text-stone-400">
                                    {formatAxis(start.at, range)}
                                </p>
                                <p className="text-base text-stone-500 tabular-nums sm:text-sm dark:text-stone-400">
                                    {formatAxis(end.at, range)}
                                </p>
                            </div>
                        )}
                    </div>
                    <div className="flex h-36 flex-col justify-between">
                        <p className="text-right text-base whitespace-nowrap text-stone-500 tabular-nums sm:text-sm dark:text-stone-400">
                            {scale.clipped && tone === 'latency' ? `${max.toLocaleString('en-US')}+ ms` : axis(max)}
                        </p>
                        <p className="text-right text-base whitespace-nowrap text-stone-500 tabular-nums sm:text-sm dark:text-stone-400">
                            {tone === 'errors' ? '0%' : '0 ms'}
                        </p>
                    </div>
                </div>
            )}
        </div>
    );
}

function ProblemTable({ rows }: { rows: Problem[] }) {
    return (
        <div className="-mx-6 -my-2 overflow-x-auto whitespace-nowrap">
            <div className="inline-block min-w-full px-6 py-2 align-middle">
                <table className="w-full text-left">
                    <thead>
                        <tr>
                            {['When', 'List', 'Target', 'Latency', 'Result'].map((heading) => (
                                <th
                                    key={heading}
                                    className="border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100"
                                >
                                    {heading}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map((row) => (
                            <tr key={`${row.zone}-${row.target}-${row.checked_at}`}>
                                <TimeCell
                                    value={row.checked_at}
                                    className="border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap text-stone-600 tabular-nums sm:text-sm dark:border-white/5 dark:text-stone-400"
                                />
                                <td className="border-b border-stone-950/5 py-3 pr-4 text-base font-medium whitespace-nowrap sm:text-sm dark:border-white/5">
                                    {row.name}
                                </td>
                                <td className="border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap text-stone-600 sm:text-sm dark:border-white/5 dark:text-stone-400">
                                    {row.target}
                                </td>
                                <td className="border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap text-stone-600 tabular-nums sm:text-sm dark:border-white/5 dark:text-stone-400">
                                    {row.duration_ms} ms
                                </td>
                                <td className="border-b border-stone-950/5 py-3 text-base whitespace-nowrap text-stone-600 sm:text-sm dark:border-white/5 dark:text-stone-400">
                                    {row.status}
                                    {row.error ? ` · ${row.error}` : ''}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}

function AddList() {
    const dialog = useRef<HTMLDialogElement>(null);
    const formId = useId();
    const titleId = useId();

    return (
        <div className="shrink-0">
            <button type="button" onClick={() => dialog.current?.showModal()} className={primaryButton}>
                Add a list
            </button>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(36rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg bg-white p-6 text-stone-900 shadow-lg ring-1 ring-stone-950/10 backdrop:bg-stone-900/40 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:ring-white/10 dark:backdrop:bg-black/60 dark:inset-ring dark:inset-ring-white/5"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <div className="flex flex-col gap-4">
                    <h3 id={titleId} className="font-serif text-2xl tracking-tight text-balance">
                        Add a list
                    </h3>
                    <p className="max-w-[48ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        It is included in the next check for every account.
                    </p>
                    <Form
                        id={formId}
                        action="/admin/blocklists"
                        method="post"
                        errorBag="create"
                        options={{ preserveScroll: true }}
                        className="grid gap-4 sm:grid-cols-2"
                        onKeyDown={(event) => {
                            if (
                                event.key === 'Enter' &&
                                event.target instanceof HTMLElement &&
                                event.target.tagName !== 'TEXTAREA'
                            ) {
                                event.preventDefault();
                                submitForm(dialog, formId);
                            }
                        }}
                    >
                        {({ errors, processing }) => (
                            <AddBody errors={errors} processing={processing} dialog={dialog} formId={formId} />
                        )}
                    </Form>
                </div>
            </dialog>
        </div>
    );
}

function AddBody({
    errors,
    processing,
    dialog,
    formId,
}: {
    errors: Partial<Record<'name' | 'kind' | 'zone' | 'query_zone' | 'delist_url', string>>;
    processing: boolean;
    dialog: RefObject<HTMLDialogElement | null>;
    formId: string;
}) {
    const message = Object.values(errors).filter(Boolean).join(' ');
    useEffect(() => {
        if (message && dialog.current && !dialog.current.open) dialog.current.showModal();
    }, [message, dialog]);

    return (
        <>
            <ListFields errors={errors} />
            <div className="flex justify-end gap-3 sm:col-span-2">
                <button type="button" onClick={() => dialog.current?.close()} className={secondaryButton}>
                    <HitArea />
                    Cancel
                </button>
                <button
                    type="button"
                    disabled={processing}
                    onClick={() => submitForm(dialog, formId)}
                    className={primaryButton}
                >
                    Add list
                </button>
            </div>
        </>
    );
}

export function testTargetFieldHelp(kind: string): string {
    switch (kind) {
        case 'ipv6':
            return 'Use ::ffff:7f00:2 (RFC 5782 test entry).';
        case 'domain':
            return "Use the list operator's documented test domain, or TEST.";
        default:
            return 'Use 127.0.0.2 (RFC 5782 test entry).';
    }
}

function ListFields({
    list,
    errors,
}: {
    list?: List;
    errors: Partial<Record<'name' | 'kind' | 'zone' | 'test_target' | 'query_zone' | 'delist_url', string>>;
}) {
    const [kind, setKind] = useState(list?.kind ?? 'ipv4');
    useEffect(() => {
        setKind(list?.kind ?? 'ipv4');
    }, [list?.id, list?.kind]);

    return (
        <>
            <label className="grid gap-1 text-base sm:text-sm">
                Name
                <input name="name" type="text" defaultValue={list?.name} className={fieldClass} />
                {errors.name && <p className="text-red-700 dark:text-red-300">{errors.name}</p>}
            </label>
            <label className="grid gap-1 text-base sm:text-sm">
                Kind
                <span className="inline-grid grid-cols-[1fr_--spacing(8)]">
                    <select
                        name="kind"
                        defaultValue={list?.kind ?? 'ipv4'}
                        onChange={(event) => setKind(event.currentTarget.value)}
                        className={`${fieldClass} col-span-full row-start-1 appearance-none pr-8`}
                    >
                        <option value="ipv4">IPv4</option>
                        <option value="ipv6">IPv6</option>
                        <option value="domain">Domain</option>
                    </select>
                    <svg
                        viewBox="0 0 8 5"
                        width="8"
                        height="5"
                        fill="none"
                        aria-hidden="true"
                        className="pointer-events-none col-start-2 row-start-1 place-self-center"
                    >
                        <path d="M.5.5 4 4 7.5.5" className="stroke-stone-500 dark:stroke-stone-400" />
                    </svg>
                </span>
                {errors.kind && <p className="text-red-700 dark:text-red-300">{errors.kind}</p>}
            </label>
            <label className="grid gap-1 text-base sm:text-sm">
                Public zone
                <input name="zone" type="text" defaultValue={list?.zone} className={fieldClass} />
                {errors.zone && <p className="text-red-700 dark:text-red-300">{errors.zone}</p>}
            </label>
            <label className="grid gap-1 text-base sm:text-sm">
                Zone health test target
                <input name="test_target" type="text" defaultValue={list?.test_target} className={fieldClass} />
                <p className="text-base text-pretty text-stone-500 sm:text-sm dark:text-stone-400">
                    {testTargetFieldHelp(kind)}
                </p>
                {errors.test_target && <p className="text-red-700 dark:text-red-300">{errors.test_target}</p>}
            </label>
            <label className="grid gap-1 text-base sm:text-sm">
                Query zone
                <input name="query_zone" type="password" autoComplete="off" spellCheck={false} className={fieldClass} />
                {list?.has_query_zone && (
                    <span className="text-base text-pretty text-stone-500 sm:text-sm dark:text-stone-400">
                        Leave blank to keep the saved query zone.
                    </span>
                )}
                {errors.query_zone && <p className="text-red-700 dark:text-red-300">{errors.query_zone}</p>}
            </label>
            {list?.has_query_zone && (
                <label className="flex items-center gap-2 text-base text-stone-600 sm:col-span-2 sm:text-sm dark:text-stone-400">
                    <input type="checkbox" name="clear_query_zone" />
                    Remove the saved query zone
                </label>
            )}
            <label className="grid gap-1 text-base sm:col-span-2 sm:text-sm">
                Delist URL
                <input name="delist_url" type="text" defaultValue={list?.delist_url} className={fieldClass} />
                <p className="text-base text-pretty text-stone-500 sm:text-sm dark:text-stone-400">
                    {'{target}'} becomes the IP or domain.
                </p>
                {errors.delist_url && <p className="text-red-700 dark:text-red-300">{errors.delist_url}</p>}
            </label>
        </>
    );
}

function ListFilter({
    query,
    status,
    onQuery,
    onStatus,
}: {
    query: string;
    status: FilterStatus;
    onQuery: (value: string) => void;
    onStatus: (value: FilterStatus) => void;
}) {
    return (
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <input
                type="search"
                name="q"
                value={query}
                onChange={(event) => onQuery(event.target.value)}
                placeholder="Name or zone"
                aria-label="Filter lists"
                className="w-full rounded-md bg-white px-3 py-2 text-base ring-1 ring-stone-950/10 outline-none focus-visible:-outline-offset-1 focus-visible:outline-2 focus-visible:outline-blue-500 sm:max-w-xs sm:text-sm dark:bg-stone-950 dark:ring-white/10"
            />
            <div className="flex gap-1 overflow-x-auto">
                {statuses.map((option) => {
                    const selected = status === option.value;
                    return (
                        <button
                            key={option.value}
                            type="button"
                            aria-pressed={selected}
                            title={
                                option.value === 'failing'
                                    ? 'Enabled lists with an error rate of 30% or more.'
                                    : undefined
                            }
                            onClick={() => onStatus(option.value)}
                            className={
                                selected
                                    ? 'relative shrink-0 rounded-md bg-stone-100 px-3 py-1 text-sm text-stone-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:bg-stone-800 dark:text-stone-100'
                                    : 'relative shrink-0 rounded-md px-3 py-1 text-sm text-stone-500 hover:bg-stone-100 hover:text-stone-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 dark:text-stone-400 dark:hover:bg-stone-800 dark:hover:text-stone-100'
                            }
                        >
                            <HitArea />
                            {option.label}
                        </button>
                    );
                })}
            </div>
        </div>
    );
}

function ListGroup({
    title,
    lists,
    filtered,
    focusId,
    onChart,
}: {
    title: string;
    lists: List[];
    filtered?: boolean;
    focusId: number | null;
    onChart: (id: number) => void;
}) {
    const ordered = [...lists].sort(compareLists);
    return (
        <section className="@container flex flex-col gap-4">
            <div className="flex items-baseline gap-3">
                <h2 className="font-serif text-2xl tracking-tight text-balance">{title}</h2>
                {filtered && (
                    <p className="text-base text-stone-500 tabular-nums sm:text-sm dark:text-stone-400">
                        {lists.length}
                    </p>
                )}
            </div>
            <ul role="list" className="divide-y divide-stone-950/10 dark:divide-white/10">
                {ordered.map((list, index) => (
                    <li
                        key={list.id}
                        className={`flex flex-col gap-4 @min-[36rem]:flex-row @min-[36rem]:items-center @min-[36rem]:justify-between ${rowPad(index, ordered.length)}`}
                    >
                        <div className="min-w-0">
                            <div className="flex min-w-0 items-center gap-2">
                                <p className="truncate font-medium">{list.name}</p>
                                {!list.enabled && (
                                    <p className="shrink-0 rounded-full bg-stone-200 px-2.5 py-1 text-base font-medium text-stone-800 sm:px-2 sm:py-0.5 sm:text-sm dark:bg-stone-800 dark:text-stone-200">
                                        Off
                                    </p>
                                )}
                            </div>
                            <p
                                className={`truncate text-base sm:text-sm ${list.query_label ? 'font-mono text-stone-600 dark:text-stone-300' : 'text-stone-500 dark:text-stone-400'}`}
                            >
                                {list.query_label || list.zone}
                            </p>
                            <ZoneHealthLine list={list} />
                        </div>
                        <div className="flex flex-col gap-4 @min-[36rem]:flex-row @min-[36rem]:items-center">
                            <ListMetrics list={list} />
                            <div className="flex shrink-0 items-center gap-2">
                                <ChartList list={list} pressed={focusId === list.id} onChart={onChart} />
                                <EditList list={list} />
                                <ConfirmDelete action={`/admin/blocklists/${list.id}`} title={`Remove ${list.name}?`}>
                                    <p>This list is deleted for every account, including the checks stored for it.</p>
                                </ConfirmDelete>
                                <ConfirmSubmit
                                    action={`/admin/blocklists/${list.id}`}
                                    title={list.enabled ? `Disable ${list.name}?` : `Enable ${list.name}?`}
                                    label={list.enabled ? 'Disable' : 'Enable'}
                                    confirm={list.enabled ? 'Disable' : 'Enable'}
                                    danger={list.enabled}
                                    icon={list.enabled ? <PauseIcon /> : <PlayIcon />}
                                    fields={{ enabled: list.enabled ? 'false' : 'true' }}
                                >
                                    <p>
                                        {list.enabled
                                            ? `${list.zone} is left out of the next check for every account. Results already stored stay.`
                                            : `${list.zone} is included in the next check for every account.`}
                                    </p>
                                </ConfirmSubmit>
                            </div>
                        </div>
                    </li>
                ))}
            </ul>
        </section>
    );
}

function ZoneHealthLine({ list }: { list: List }) {
    const { body, when, whenSeparator } = zoneHealthSummaryParts(list);
    const help = zoneHealthHelp(list);
    const stale = zoneHealthStaleHelp(list);
    const tone =
        list.zone_health_status === 'healthy'
            ? 'text-emerald-800 dark:text-emerald-300'
            : list.zone_health_status === 'unhealthy'
              ? 'text-red-800 dark:text-red-300'
              : 'text-stone-600 dark:text-stone-400';
    return (
        <div className="mt-2 flex max-w-[56ch] flex-col gap-1">
            <p className={`text-base text-pretty sm:text-sm ${tone}`}>
                <span>{body}</span>
                {when ? (
                    <span>
                        {whenSeparator}
                        {when}
                    </span>
                ) : null}
            </p>
            {stale ? (
                <p className="text-base text-pretty text-amber-800 sm:text-sm dark:text-amber-300">{stale}</p>
            ) : null}
            {help ? (
                <p className="text-base text-pretty text-stone-600 sm:text-sm dark:text-stone-400">{help}</p>
            ) : null}
        </div>
    );
}

function ListMetrics({ list }: { list: List }) {
    if (list.queries === 0) {
        return (
            <p className="text-base text-pretty text-stone-500 sm:text-sm dark:text-stone-400">
                No lookups in this period.
            </p>
        );
    }
    const percent = errorPercent(list);
    const items = [
        { label: 'Errors', value: formatRate(percent), tone: zoneTone(percent) },
        { label: 'Latency', value: `${list.average_ms} ms`, tone: 'text-stone-900 dark:text-stone-100' },
        { label: 'Lookups', value: list.queries.toLocaleString('en-US'), tone: 'text-stone-900 dark:text-stone-100' },
    ];
    return (
        <div className="grid grid-cols-3 gap-4">
            {items.map((item) => (
                <div key={item.label} className="grid gap-1 text-right">
                    <p className="text-base text-stone-500 sm:text-sm dark:text-stone-400">{item.label}</p>
                    <p className={`text-base tabular-nums sm:text-sm ${item.tone}`}>{item.value}</p>
                </div>
            ))}
        </div>
    );
}

function ChartList({ list, pressed, onChart }: { list: List; pressed: boolean; onChart: (id: number) => void }) {
    return (
        <Tip label="Chart">
            <button
                type="button"
                aria-label={`Chart ${list.name}`}
                aria-pressed={pressed}
                onClick={() => onChart(list.id)}
                className={`${iconButtonClass()} relative focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500 ${pressed ? 'bg-stone-100 text-stone-900 dark:bg-stone-800 dark:text-stone-100' : ''}`}
            >
                <HitArea />
                <ChartIcon />
            </button>
        </Tip>
    );
}

function EditList({ list }: { list: List }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const formId = useId();
    const titleId = useId();

    return (
        <>
            <Tip label="Edit">
                <button
                    type="button"
                    aria-label="Edit"
                    onClick={() => dialog.current?.showModal()}
                    className={`${iconButtonClass()} relative focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500`}
                >
                    <HitArea />
                    <PencilIcon />
                </button>
            </Tip>
            <dialog
                ref={dialog}
                aria-labelledby={titleId}
                className="fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! w-[min(36rem,calc(100vw-2rem))]! -translate-x-1/2 -translate-y-1/2 rounded-lg bg-white p-6 text-stone-900 shadow-lg ring-1 ring-stone-950/10 backdrop:bg-stone-900/40 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:ring-white/10 dark:backdrop:bg-black/60 dark:inset-ring dark:inset-ring-white/5"
                onClick={(event) => {
                    if (event.target === dialog.current) dialog.current?.close();
                }}
            >
                <div className="flex flex-col gap-4">
                    <h3 id={titleId} className="font-serif text-2xl tracking-tight text-balance">
                        Edit {list.name}?
                    </h3>
                    <p className="max-w-[48ch] text-base/7 text-pretty text-stone-600 sm:text-sm/6 dark:text-stone-400">
                        The public zone is what customers see. A query zone replaces it for the DNS lookup only.
                    </p>
                    <Form
                        id={formId}
                        action={`/admin/blocklists/${list.id}/edit`}
                        method="post"
                        errorBag={`edit-${list.id}`}
                        options={{ preserveScroll: true }}
                        className="grid gap-4 sm:grid-cols-2"
                        onKeyDown={(event) => {
                            if (
                                event.key === 'Enter' &&
                                event.target instanceof HTMLElement &&
                                event.target.tagName !== 'TEXTAREA'
                            ) {
                                event.preventDefault();
                                submitForm(dialog, formId);
                            }
                        }}
                    >
                        {({ errors, processing }) => (
                            <EditBody
                                list={list}
                                errors={errors}
                                processing={processing}
                                dialog={dialog}
                                formId={formId}
                            />
                        )}
                    </Form>
                </div>
            </dialog>
        </>
    );
}

function EditBody({
    list,
    errors,
    processing,
    dialog,
    formId,
}: {
    list: List;
    errors: Partial<Record<'name' | 'kind' | 'zone' | 'test_target' | 'query_zone' | 'delist_url', string>>;
    processing: boolean;
    dialog: RefObject<HTMLDialogElement | null>;
    formId: string;
}) {
    const message = Object.values(errors).filter(Boolean).join(' ');
    useEffect(() => {
        if (message && dialog.current && !dialog.current.open) dialog.current.showModal();
    }, [message, dialog]);

    return (
        <>
            <ListFields list={list} errors={errors} />
            <div className="flex justify-end gap-3 sm:col-span-2">
                <button type="button" onClick={() => dialog.current?.close()} className={secondaryButton}>
                    <HitArea />
                    Cancel
                </button>
                <button
                    type="button"
                    disabled={processing}
                    onClick={() => submitForm(dialog, formId)}
                    className={primaryButton}
                >
                    Save
                </button>
            </div>
        </>
    );
}

function HitArea() {
    return (
        <span
            aria-hidden="true"
            className="pointer-fine:hidden absolute top-1/2 left-1/2 size-[max(100%,3rem)] -translate-1/2"
        />
    );
}

function submitForm(dialog: RefObject<HTMLDialogElement | null>, formId: string) {
    const top = window.scrollY;
    dialog.current?.close();
    window.scrollTo(0, top);
    const form = document.getElementById(formId);
    if (form instanceof HTMLFormElement) form.requestSubmit();
}

function viewOf(list: List, range: Range, activity?: ActivityByList): List {
    const stats = statsFor(list, range, activity);
    return { ...list, queries: stats.queries, errors: stats.errors, average_ms: stats.average_ms };
}

function statsFor(list: List, range: Range, activity?: ActivityByList): Activity {
    const row = activity?.[range]?.[String(list.id)];
    if (row) return row;
    if (range === 'day') return { queries: list.queries, errors: list.errors, average_ms: list.average_ms };
    return { queries: 0, errors: 0, average_ms: 0 };
}

function isFailing(list: List, stats: Activity): boolean {
    if (!list.enabled || stats.queries === 0) return false;
    return Math.round((stats.errors / stats.queries) * 100) >= 30;
}

function compareLists(a: List, b: List): number {
    if (a.enabled !== b.enabled) return a.enabled ? -1 : 1;
    const aIssue = hasIssue(a);
    const bIssue = hasIssue(b);
    if (aIssue !== bIssue) return aIssue ? -1 : 1;
    return a.name.localeCompare(b.name, undefined, { sensitivity: 'base' });
}

function hasIssue(list: List): boolean {
    return isFailing(list, list);
}

function errorPercent(list: List): number | null {
    if (list.queries === 0) return null;
    return Math.round((list.errors / list.queries) * 100);
}

function zoneTone(percent: number | null): string {
    if (percent == null) return 'text-stone-500 dark:text-stone-400';
    if (percent >= 60) return 'font-medium text-red-700 dark:text-red-300';
    if (percent >= 30) return 'font-medium text-amber-700';
    return 'text-stone-900 dark:text-stone-100';
}

function formatRate(rate: number | null): string {
    if (rate == null) return '—';
    const rounded = Math.round(rate * 10) / 10;
    return `${Number.isInteger(rounded) ? rounded.toFixed(0) : rounded.toFixed(1)}%`;
}

function rateOf(queries: number, errors: number): number | null {
    if (queries === 0) return null;
    return (errors / queries) * 100;
}

function summarize(points: Point[]) {
    let queries = 0;
    let errors = 0;
    let duration = 0;
    for (const point of points) {
        queries += point.queries;
        errors += point.errors;
        duration += point.duration_ms;
    }
    return {
        queries,
        errors,
        average: queries > 0 ? Math.round(duration / queries) : 0,
        rate: queries > 0 ? (errors / queries) * 100 : null,
    };
}

function chartScale(
    fleet: Array<number | null>,
    lines: TrendLine[],
    floor: number,
    clampToFleet: boolean,
): { present: number[]; max: number; clipped: boolean } {
    const fleetValues = fleet.filter((item): item is number => item != null);
    const lineValues = lines.flatMap((line) => line.values.filter((item): item is number => item != null));
    if (!clampToFleet) {
        const present = [...fleetValues, ...lineValues];
        return { present, max: axisMax(present, floor), clipped: false };
    }
    const max = axisMax(fleetValues, floor);
    return {
        present: fleetValues.length > 0 ? fleetValues : lineValues,
        max,
        clipped: lineValues.some((value) => value > max),
    };
}

function axisMax(values: number[], floor: number): number {
    const peak = values.reduce((max, value) => Math.max(max, value), 0);
    if (peak <= floor) return floor;
    const exp = 10 ** Math.floor(Math.log10(peak));
    const scaled = peak / exp;
    const nice = scaled <= 1 ? 1 : scaled <= 2 ? 2 : scaled <= 5 ? 5 : 10;
    return nice * exp;
}

type Coord = { x: number; y: number };

function segments(values: Array<number | null>, max: number): Coord[][] {
    const out: Coord[][] = [];
    let current: Coord[] = [];
    values.forEach((value, i) => {
        if (value == null) {
            if (current.length) out.push(current);
            current = [];
            return;
        }
        current.push({ x: cursorPercent(i, values.length), y: plotY(value, max) });
    });
    if (current.length) out.push(current);
    return out;
}

function cursorPercent(index: number, count: number): number {
    if (count <= 1) return 50;
    return (index / (count - 1)) * 100;
}

function plotY(value: number, max: number): number {
    if (max <= 0) return 92;
    const shown = Math.min(Math.max(value, 0), max);
    return 8 + (1 - shown / max) * 84;
}

function linePath(coords: Coord[]): string {
    return coords.map((coord, i) => `${i === 0 ? 'M' : 'L'}${coord.x.toFixed(2)} ${coord.y.toFixed(2)}`).join(' ');
}

function areaPath(coords: Coord[]): string {
    const first = coords[0];
    const last = coords[coords.length - 1];
    return `${linePath(coords)} L${last.x.toFixed(2)} 92 L${first.x.toFixed(2)} 92 Z`;
}

function cursorStyle(x: number, y?: number): CSSProperties {
    const style: Record<string, string> = { '--cursor': `${x}%` };
    if (y != null) style['--cursor-y'] = `${y}%`;
    return style as CSSProperties;
}

function cursorIndex(event: PointerEvent<HTMLDivElement>, count: number): number {
    const rect = event.currentTarget.getBoundingClientRect();
    const ratio = rect.width === 0 ? 0 : (event.clientX - rect.left) / rect.width;
    return Math.min(count - 1, Math.max(0, Math.round(ratio * (count - 1))));
}

function moveCursor(
    event: KeyboardEvent,
    count: number,
    index: number | null,
    onIndex: (index: number | null) => void,
) {
    if (count === 0) return;
    if (event.key === 'Home') {
        event.preventDefault();
        onIndex(0);
    } else if (event.key === 'End') {
        event.preventDefault();
        onIndex(count - 1);
    } else if (event.key === 'ArrowRight' || event.key === 'ArrowLeft') {
        event.preventDefault();
        const start = index ?? (event.key === 'ArrowRight' ? -1 : count);
        const next = event.key === 'ArrowRight' ? start + 1 : start - 1;
        onIndex(Math.min(count - 1, Math.max(0, next)));
    }
}

function formatBucket(at: string): string {
    const date = new Date(at);
    if (Number.isNaN(date.getTime())) return '';
    return date.toLocaleString();
}

function formatAxis(at: string, range: Range): string {
    const date = new Date(at);
    if (Number.isNaN(date.getTime())) return '';
    if (range === 'day') return date.toLocaleString(undefined, { hour: 'numeric' });
    return date.toLocaleString(undefined, { month: 'short', day: 'numeric' });
}

function rowPad(index: number, count: number): string {
    if (count === 1) return 'py-4';
    if (index === 0) return 'pb-4';
    if (index === count - 1) return 'pt-4';
    return 'py-4';
}

function Icon({ children }: { children: ReactNode }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            strokeWidth="1.5"
            aria-hidden="true"
            className="size-5 shrink-0 stroke-current"
        >
            {children}
        </svg>
    );
}

function ChartIcon() {
    return (
        <Icon>
            <path strokeLinecap="round" strokeLinejoin="round" d="M3.75 19.25h16.5M6 16.5l3.2-4.2 2.6 2.2L16.5 7.5" />
        </Icon>
    );
}

function PencilIcon() {
    return (
        <Icon>
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10"
            />
        </Icon>
    );
}

function PauseIcon() {
    return (
        <Icon>
            <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 5.25v13.5m-7.5-13.5v13.5" />
        </Icon>
    );
}

function PlayIcon() {
    return (
        <Icon>
            <path
                strokeLinecap="round"
                strokeLinejoin="round"
                d="M5.25 5.653c0-.856.917-1.398 1.667-.986l11.54 6.347a1.125 1.125 0 0 1 0 1.972l-11.54 6.347a1.125 1.125 0 0 1-1.667-.986V5.653Z"
            />
        </Icon>
    );
}

Blocklists.layout = (page: ReactNode) => pageLayout(page);
