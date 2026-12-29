import { useEffect, useLayoutEffect } from 'react';
import { useSetAtom } from 'jotai';
import { textDirection } from '../../utils/format';
import { useLanguageSettled, useSelectedLanguage } from '../../utils/i18n';
import { textDirectionAtom } from './uiTheme';

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

// Mirrors the page for languages that are written from right to left. Mount once in
// a layout.
export const useApplyTextDirection = () => {
  const { lang } = useSelectedLanguage();
  const isSettled = useLanguageSettled();
  const setDirection = useSetAtom(textDirectionAtom);
  const direction = textDirection(lang);
  useIsomorphicLayoutEffect(() => {
    // public/ui-boot.js has set the direction already.
    if (!isSettled) return undefined;
    document.documentElement.dir = direction;
    setDirection(direction);
    return () => {
      document.documentElement.removeAttribute('dir');
      setDirection('ltr');
    };
  }, [direction, isSettled, setDirection]);
};
