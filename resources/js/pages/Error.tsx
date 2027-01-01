interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh items-center justify-center bg-stone-50 px-4 text-stone-900 sm:px-6 dark:bg-stone-950 dark:text-stone-100">
            <main className="flex items-center gap-4 text-stone-500 dark:text-stone-400">
                <span className="border-r border-stone-950/10 pr-4 text-lg font-medium text-stone-900 dark:border-white/10 dark:text-stone-100">
                    {error.status}
                </span>
                <p className="text-base sm:text-sm">{error.message}</p>
            </main>
        </div>
    );
}
