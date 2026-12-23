import { useCallback, useEffect, useLayoutEffect } from 'react';
import { atom, useAtomValue, useSetAtom } from 'jotai';

export type UiTheme = 'dark' | 'light';

// Also read by public/ui-boot.js, which applies the stored choice before
// first paint.
export const UI_THEME_STORAGE_KEY = 'djl-ui-theme';

// The viewer page is always dark by default and is customized through the
// admin's appearance settings. Only the admin offers a light/dark choice.
export const uiThemeAtom = atom<UiTheme>('dark');

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

const readPreferredTheme = (): UiTheme => {
  try {
    const stored = window.localStorage.getItem(UI_THEME_STORAGE_KEY);
    if (stored === 'dark' || stored === 'light') return stored;
  } catch {
    // Storage can be blocked. Fall through to the system preference.
  }
  return window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
};

// Mount once in the admin layout. Restores the dark default on unmount so the
// viewer page never inherits the admin's choice.
export const useApplyUiTheme = () => {
  const setTheme = useSetAtom(uiThemeAtom);
  useIsomorphicLayoutEffect(() => {
    const preferred = readPreferredTheme();
    document.documentElement.dataset.theme = preferred;
    setTheme(preferred);
    return () => {
      delete document.documentElement.dataset.theme;
      setTheme('dark');
    };
  }, [setTheme]);
};

export const useUiTheme = (): [UiTheme, (next: UiTheme) => void] => {
  const theme = useAtomValue(uiThemeAtom);
  const setAtomTheme = useSetAtom(uiThemeAtom);
  const setTheme = useCallback(
    (next: UiTheme) => {
      document.documentElement.dataset.theme = next;
      try {
        window.localStorage.setItem(UI_THEME_STORAGE_KEY, next);
      } catch {
        // The choice still applies for this visit when storage is blocked.
      }
      setAtomTheme(next);
    },
    [setAtomTheme],
  );
  return [theme, setTheme];
};
