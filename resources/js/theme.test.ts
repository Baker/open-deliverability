// @vitest-environment happy-dom

import { afterEach, describe, expect, it, vi } from 'vitest';

import { applyStoredTheme, startThemeSync, toggleTheme, watchStoredTheme } from './theme';

describe('theme', () => {
    afterEach(() => {
        document.documentElement.classList.remove('light', 'dark');
        localStorage.removeItem('theme');
        vi.restoreAllMocks();
    });

    it('applyStoredTheme with empty storage removes theme classes', () => {
        document.documentElement.classList.add('dark');
        applyStoredTheme();
        expect(document.documentElement.classList.contains('dark')).toBe(false);
    });

    it('applyStoredTheme honors saved light and dark choices', () => {
        localStorage.setItem('theme', 'dark');
        applyStoredTheme();
        expect(document.documentElement.classList.contains('dark')).toBe(true);

        localStorage.setItem('theme', 'light');
        applyStoredTheme();
        expect(document.documentElement.classList.contains('light')).toBe(true);
    });

    it('toggleTheme flips based on the current class', () => {
        document.documentElement.classList.add('dark');
        toggleTheme();
        expect(document.documentElement.classList.contains('light')).toBe(true);
        expect(localStorage.getItem('theme')).toBe('light');

        toggleTheme();
        expect(document.documentElement.classList.contains('dark')).toBe(true);
    });

    it('toggleTheme uses system preference when no class is set', () => {
        vi.spyOn(window, 'matchMedia').mockImplementation(() => ({ matches: true }) as MediaQueryList);
        toggleTheme();
        expect(document.documentElement.classList.contains('light')).toBe(true);
    });

    it('still applies toggle when persistence fails', () => {
        document.documentElement.classList.add('dark');
        vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
            throw new Error('blocked');
        });
        toggleTheme();
        expect(document.documentElement.classList.contains('light')).toBe(true);
    });

    it('watchStoredTheme reacts to storage events', () => {
        const stop = watchStoredTheme();
        localStorage.setItem('theme', 'dark');
        window.dispatchEvent(new StorageEvent('storage', { key: 'theme', newValue: 'dark' }));
        expect(document.documentElement.classList.contains('dark')).toBe(true);
        window.dispatchEvent(new StorageEvent('storage', { key: 'other', newValue: 'light' }));
        window.dispatchEvent(new StorageEvent('storage', { key: null }));
        stop();
    });

    it('startThemeSync only boots once', () => {
        localStorage.setItem('theme', 'light');
        startThemeSync();
        expect(document.documentElement.classList.contains('light')).toBe(true);
        document.documentElement.classList.remove('light');
        startThemeSync();
        expect(document.documentElement.classList.contains('light')).toBe(false);
    });

    it('clears classes when stored theme is invalid', () => {
        document.documentElement.classList.add('dark');
        localStorage.setItem('theme', 'system');
        applyStoredTheme();
        expect(document.documentElement.classList.contains('dark')).toBe(false);
    });

    it('ignores broken localStorage', () => {
        vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
            throw new Error('blocked');
        });
        expect(() => applyStoredTheme()).not.toThrow();
    });

    it('toggles without matchMedia', () => {
        vi.spyOn(window, 'matchMedia').mockImplementation(() => {
            throw new Error('blocked');
        });
        toggleTheme();
        expect(document.documentElement.classList.contains('dark')).toBe(true);
    });
});
