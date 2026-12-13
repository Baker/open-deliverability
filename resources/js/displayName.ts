export function displayName(value: string): string {
    const chars = Array.from(value);
    if (chars.length === 0) return value;
    chars[0] = chars[0].toUpperCase();
    return chars.join('');
}
