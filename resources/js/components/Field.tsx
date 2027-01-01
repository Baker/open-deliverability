import { errorClass, fieldClass, labelClass, labelTextClass } from '../ui';

export default function Field({
    label,
    name,
    type = 'text',
    error,
    autoComplete,
    defaultValue,
    readOnly,
}: {
    label: string;
    name: string;
    type?: string;
    error?: string;
    autoComplete?: string;
    defaultValue?: string;
    readOnly?: boolean;
}) {
    return (
        <label className={labelClass}>
            <span className={labelTextClass}>{label}</span>
            <input
                name={name}
                type={type}
                autoComplete={autoComplete}
                defaultValue={defaultValue}
                readOnly={readOnly}
                aria-invalid={error ? true : undefined}
                className={`mt-1 ${fieldClass}`}
            />
            {error && <span className={errorClass}>{error}</span>}
        </label>
    );
}
