import { useCallback, useEffect, useLayoutEffect } from 'react';
import { atom, useAtomValue, useSetAtom } from 'jotai';

export type UiTheme = 'dark' | 'light';

// Also read by public/ui-boot.js, which applies the stored choice before
// first paint.
export const UI_THEME_STORAGE_KEY = 'djl-ui-theme';

// The admin starts in the theme of the system. The site itself starts dark,
// because people come to watch video. Embeds are always dark.
export const uiThemeAtom = atom<UiTheme>('dark');

// Which way the text of the page runs. Only the layout of the site sets it: the
// admin and the embeds are not made to be mirrored.
export const textDirectionAtom = atom<'ltr' | 'rtl'>('ltr');

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

const readPreferredTheme = (fallback?: UiTheme): UiTheme => {
  try {
    const stored = window.localStorage.getItem(UI_THEME_STORAGE_KEY);
    if (stored === 'dark' || stored === 'light') return stored;
  } catch {
    // Storage can be blocked. Fall through to the system preference.
  }
  if (fallback) return fallback;
  return window.matchMedia?.('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
};

// Mount once in a layout. Without a fallback the system decides for somebody who
// has not chosen. Restores the dark default on unmount, so that a page without a
// theme never inherits the choice.
export const useApplyUiTheme = (fallback?: UiTheme) => {
  const setTheme = useSetAtom(uiThemeAtom);
  useIsomorphicLayoutEffect(() => {
    const preferred = readPreferredTheme(fallback);
    document.documentElement.dataset.theme = preferred;
    setTheme(preferred);
    return () => {
      delete document.documentElement.dataset.theme;
      setTheme('dark');
    };
  }, [setTheme, fallback]);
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
