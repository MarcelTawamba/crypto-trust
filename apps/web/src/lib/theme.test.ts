import { describe, expect, it, vi } from 'vitest';
import { THEME_STORAGE_KEY, applyTheme, resolveInitialTheme } from './theme';

describe('theme helpers', () => {
  it('prefers explicit saved theme over system preference', () => {
    const lightStorage = { getItem: vi.fn(() => 'light') };
    const darkStorage = { getItem: vi.fn(() => 'dark') };

    expect(resolveInitialTheme(lightStorage, true)).toBe('light');
    expect(resolveInitialTheme(darkStorage, false)).toBe('dark');
  });

  it('falls back to system preference when no saved theme exists', () => {
    const emptyStorage = { getItem: vi.fn(() => null) };
    expect(resolveInitialTheme(emptyStorage, true)).toBe('dark');
    expect(resolveInitialTheme(emptyStorage, false)).toBe('light');
  });

  it('ignores invalid saved values and uses fallback', () => {
    const badStorage = { getItem: vi.fn(() => 'sepia') };
    expect(resolveInitialTheme(badStorage, true)).toBe('dark');
  });

  it('applies dark class and persists selection to storage', () => {
    const toggle = vi.fn(() => true);
    const setItem = vi.fn();

    applyTheme('dark', { classList: { toggle } }, { setItem });
    expect(toggle).toHaveBeenCalledWith('dark', true);
    expect(setItem).toHaveBeenCalledWith(THEME_STORAGE_KEY, 'dark');

    applyTheme('light', { classList: { toggle } }, { setItem });
    expect(toggle).toHaveBeenCalledWith('dark', false);
    expect(setItem).toHaveBeenCalledWith(THEME_STORAGE_KEY, 'light');
  });
});
