import { useCallback, useEffect, useLayoutEffect, useState } from 'react';

// Also read by public/ui-boot.js, which draws a collapsed sidebar collapsed
// from the first frame.
const RAIL_STORAGE_KEY = 'djl-admin-rail';

const useIsomorphicLayoutEffect = typeof window === 'undefined' ? useEffect : useLayoutEffect;

export const useSidebarRail = (): [boolean, () => void] => {
  const [rail, setRail] = useState(false);

  useIsomorphicLayoutEffect(() => {
    let stored = false;
    try {
      stored = window.localStorage.getItem(RAIL_STORAGE_KEY) === '1';
    } catch {
      // Storage can be blocked. The sidebar starts expanded.
    }
    setRail(stored);
    document.documentElement.toggleAttribute('data-admin-rail', stored);
    return () => document.documentElement.removeAttribute('data-admin-rail');
  }, []);

  const toggle = useCallback(() => {
    setRail(current => {
      const next = !current;
      document.documentElement.toggleAttribute('data-admin-rail', next);
      try {
        window.localStorage.setItem(RAIL_STORAGE_KEY, next ? '1' : '0');
      } catch {
        // The choice still applies for this visit.
      }
      return next;
    });
  }, []);

  return [rail, toggle];
};
