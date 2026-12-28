import { Form } from '@inertiajs/react';
import { useState, type DragEvent } from 'react';

import { compactPrimaryButtonClass, errorClass, primaryButtonClass } from '../ui';

export default function ImportDropzone({ action, compact = false }: { action: string; compact?: boolean }) {
    const [name, setName] = useState('');
    const [dragging, setDragging] = useState(false);

    function takeFile(file: File | undefined, input: HTMLInputElement | null) {
        if (!file || !input) return;
        const transfer = new DataTransfer();
        transfer.items.add(file);
        input.files = transfer.files;
        setName(file.name);
    }

    function onDrop(event: DragEvent<HTMLLabelElement>) {
        event.preventDefault();
        setDragging(false);
        const input = event.currentTarget.querySelector('input');
        takeFile(event.dataTransfer.files[0], input);
    }

    return (
        <Form action={action} method="post" encType="multipart/form-data">
            {({ errors, processing }) => (
                <>
                    <label
                        onDragOver={(event) => {
                            event.preventDefault();
                            setDragging(true);
                        }}
                        onDragLeave={() => setDragging(false)}
                        onDrop={onDrop}
                        className={`flex cursor-pointer flex-col items-center rounded-lg border border-dashed px-4 py-10 text-center text-base sm:text-sm ${
                            dragging
                                ? 'border-stone-900 bg-stone-100 dark:border-stone-100 dark:bg-stone-800'
                                : 'border-stone-950/20 bg-white dark:border-white/20 dark:bg-stone-900'
                        }`}
                    >
                        <span className="font-medium text-stone-800 dark:text-stone-200">
                            Drop a CSV here, or choose a file
                        </span>
                        <span className="mt-1 text-stone-500 dark:text-stone-400">{name || 'CSV files only'}</span>
                        <input
                            type="file"
                            name="file"
                            accept=".csv,text/csv"
                            aria-label="CSV file"
                            className="sr-only"
                            onChange={(event) => setName(event.currentTarget.files?.[0]?.name ?? '')}
                        />
                    </label>
                    {errors.file && (
                        <span className={errorClass}>{errors.file}</span>
                    )}
                    <button
                        type="submit"
                        disabled={processing}
                        className={`mt-4 ${compact ? compactPrimaryButtonClass : primaryButtonClass}`}
                    >
                        Upload
                    </button>
                </>
            )}
        </Form>
    );
}
