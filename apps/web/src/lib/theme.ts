import { useCallback, useEffect, useState } from 'react';

export type Theme = 'light' | 'dark';

export const THEME_STORAGE_KEY = 'crypto-trust-theme';

interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

export function resolveInitialTheme(
  storage: Pick<StorageLike, 'getItem'> | null = typeof window !== 'undefined'
    ? window.localStorage
    : null,
  prefersDark = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
    ? window.matchMedia('(prefers-color-scheme: dark)').matches
    : false,
): Theme {
  try {
    const saved = storage?.getItem(THEME_STORAGE_KEY);
    if (saved === 'light' || saved === 'dark') return saved;
  } catch {
    // Ignore storage access errors (private browsing / restricted iframes).
  }
  return prefersDark ? 'dark' : 'light';
}

export function applyTheme(
  theme: Theme,
  root: { classList: { toggle(name: string, force?: boolean): boolean } } | null = typeof document !==
  'undefined'
    ? document.documentElement
    : null,
  storage: Pick<StorageLike, 'setItem'> | null = typeof window !== 'undefined'
    ? window.localStorage
    : null,
): void {
  root?.classList.toggle('dark', theme === 'dark');
  try {
    storage?.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // Ignore storage access errors.
  }
}

export function useTheme() {
  const [theme, setThemeState] = useState<Theme>(() => resolveInitialTheme());

  useEffect(() => {
    applyTheme(theme);
  }, [theme]);

  const setTheme = useCallback((next: Theme) => {
    setThemeState(next);
  }, []);

  const toggleTheme = useCallback(() => {
    setThemeState((prev) => (prev === 'dark' ? 'light' : 'dark'));
  }, []);

  return { theme, setTheme, toggleTheme };
}
