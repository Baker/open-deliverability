import { ChevronDownIcon } from '@heroicons/react/16/solid';

export default function SelectChevron() {
    return (
        <ChevronDownIcon
            aria-hidden="true"
            className="pointer-events-none col-start-2 row-start-1 size-4 shrink-0 place-self-center fill-stone-500 dark:fill-stone-400"
        />
    );
}

export const selectWrapClass = 'inline-grid w-full grid-cols-[1fr_--spacing(8)]';
