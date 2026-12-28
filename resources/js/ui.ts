export const focusRingClass =
    'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-500';

export const pageClass = 'flex flex-col gap-10';

export const pageHeaderClass = 'flex flex-col gap-2';

export const pageTitleClass = 'font-serif text-3xl tracking-tight text-balance';

export const sectionTitleClass = 'font-serif text-2xl tracking-tight text-balance';

export const bodyTextClass = 'text-base sm:text-sm';

export const leadClass = `${bodyTextClass} text-pretty text-stone-600 dark:text-stone-400`;

export const mutedClass = `${bodyTextClass} text-stone-500 dark:text-stone-400`;

export const backLinkClass =
    `${bodyTextClass} text-stone-500 hover:text-stone-800 dark:text-stone-400 dark:hover:text-stone-200`;

export const dialogBodyClass =
    `mt-4 flex flex-col gap-3 ${bodyTextClass} leading-relaxed text-pretty text-stone-600 dark:text-stone-400`;

export const iconClass = 'size-4 shrink-0';

export const primaryButtonClass =
    `rounded-md bg-stone-900 px-3 py-2 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300 ${focusRingClass}`;

export const compactPrimaryButtonClass =
    `rounded-md bg-stone-900 px-3 py-1.5 text-sm text-white hover:bg-stone-700 disabled:opacity-60 dark:bg-stone-100 dark:text-stone-900 dark:hover:bg-stone-300 ${focusRingClass}`;

export const secondaryButtonClass =
    `rounded-md px-3 py-2 text-sm text-stone-800 ring-1 ring-stone-950/10 hover:bg-stone-50 disabled:opacity-60 dark:text-stone-200 dark:ring-white/10 dark:hover:bg-stone-800 ${focusRingClass}`;

export const compactSecondaryButtonClass =
    `rounded-md px-3 py-1.5 text-sm text-stone-800 ring-1 ring-stone-950/10 hover:bg-stone-50 disabled:opacity-60 dark:text-stone-200 dark:ring-white/10 dark:hover:bg-stone-800 ${focusRingClass}`;

export const dangerButtonClass =
    `rounded-md bg-red-700 px-3 py-1.5 text-sm text-white hover:bg-red-800 disabled:opacity-60 ${focusRingClass}`;

export const ghostButtonClass =
    `rounded-md px-3 py-1.5 text-sm hover:bg-stone-100 dark:hover:bg-stone-800 ${focusRingClass}`;

export const fieldClass =
    'w-full rounded-md bg-white px-3 py-2 text-base ring-1 ring-stone-950/10 outline-none focus-visible:-outline-offset-1 focus-visible:outline-2 focus-visible:outline-blue-500 max-sm:text-base sm:text-sm dark:bg-stone-950 dark:ring-white/10';

export const selectClass = `${fieldClass} appearance-none pr-8`;

export const labelClass = `block ${bodyTextClass}`;

export const labelTextClass = 'font-medium text-stone-700 dark:text-stone-300';

export const errorClass = `mt-1 block ${bodyTextClass} text-red-700 dark:text-red-300`;

export const dialogClass =
    'fixed! top-1/2! right-auto! bottom-auto! left-1/2! m-0! h-fit! -translate-x-1/2 -translate-y-1/2 rounded-lg bg-white p-6 text-stone-900 shadow-lg ring-1 ring-stone-950/10 backdrop:bg-stone-900/40 dark:bg-stone-900 dark:text-stone-100 dark:shadow-none dark:ring-white/10 dark:inset-ring dark:inset-ring-white/5 dark:backdrop:bg-black/60';

export const dialogSmClass = `${dialogClass} w-[min(28rem,calc(100vw-2rem))]!`;

export const dialogMdClass = `${dialogClass} w-[min(32rem,calc(100vw-2rem))]!`;

export const dialogLgClass = `${dialogClass} w-[min(36rem,calc(100vw-2rem))]!`;

export const listClass = 'divide-y divide-stone-950/10 dark:divide-white/10';

export const listRowClass = 'flex items-center justify-between gap-4 py-3';

export const listRowStackClass =
    'flex flex-col gap-3 py-3 sm:flex-row sm:items-center sm:justify-between';

export const emptyClass = `py-6 ${mutedClass}`;

export const wellClass = 'rounded-lg bg-stone-100 p-4 dark:bg-stone-900';

export const panelClass =
    'rounded-lg bg-white p-5 ring-1 ring-stone-950/10 dark:bg-stone-900 dark:ring-white/10 dark:inset-ring dark:inset-ring-white/5';

export const bannerClass =
    `flex items-start justify-between gap-4 rounded-lg bg-white px-4 py-3 ${bodyTextClass} ring-1 ring-stone-950/10 dark:bg-stone-900 dark:ring-white/10`;

export const popoverClass =
    'rounded-lg bg-white p-1 shadow-lg ring-1 ring-stone-950/10 dark:bg-stone-900 dark:shadow-none dark:ring-white/10';

export const dividerClass = 'border-stone-950/10 dark:border-white/10';

export const tableWrapClass = '-mx-4 -my-2 overflow-x-auto whitespace-nowrap sm:-mx-6';

export const tableInnerClass = 'inline-block min-w-full px-4 py-2 align-middle sm:px-6';

export const tableHeadClass =
    'border-b border-stone-950/10 py-3 pr-4 text-base font-medium whitespace-nowrap text-stone-900 last:pr-0 sm:text-sm dark:border-white/10 dark:text-stone-100';

export const tableCellClass =
    'border-b border-stone-950/5 py-3 pr-4 text-base whitespace-nowrap last:pr-0 sm:text-sm dark:border-white/5';

export const badgeClass = `rounded-full px-2 py-0.5 ${bodyTextClass} font-medium`;

export const chipClass =
    `max-w-40 shrink-0 truncate rounded-full bg-stone-100 px-2 py-0.5 ${bodyTextClass} font-medium text-stone-700 dark:bg-stone-800 dark:text-stone-300`;
