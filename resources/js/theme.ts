const storageKey = 'theme';

function readTheme(): 'light' | 'dark' | null | undefined {
    try {
        const value = localStorage.getItem(storageKey);
        return value === 'light' || value === 'dark' ? value : null;
    } catch {
        return undefined;
    }
}

export function applyStoredTheme() {
    const theme = readTheme();
    if (theme === undefined) return;
    const root = document.documentElement;
    root.classList.remove('light', 'dark');
    if (theme) root.classList.add(theme);
}

function systemIsDark() {
    try {
        return window.matchMedia('(prefers-color-scheme: dark)').matches;
    } catch {
        return false;
    }
}

export function toggleTheme() {
    const root = document.documentElement;
    const chosen = root.classList.contains('dark') ? 'dark' : root.classList.contains('light') ? 'light' : null;
    const dark = chosen === 'dark' || (chosen === null && systemIsDark());
    const next = dark ? 'light' : 'dark';
    root.classList.remove('light', 'dark');
    root.classList.add(next);
    try {
        localStorage.setItem(storageKey, next);
    } catch {
        // The choice still applies until this tab closes.
    }
}

export function watchStoredTheme() {
    const onStorage = (event: StorageEvent) => {
        if (event.key !== null && event.key !== storageKey) return;
        applyStoredTheme();
    };
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
}

let started = false;

export function startThemeSync() {
    if (typeof window === 'undefined' || started) return;
    started = true;
    applyStoredTheme();
    watchStoredTheme();
}
