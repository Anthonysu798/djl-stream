import { useCallback, useEffect, useState } from 'react';

// Also read by public/ui-boot.js, which folds the rail before first paint.
const RAIL_STORAGE_KEY = 'djl-rail';

// Whether the visitor folded the list of channels to pictures only.
export const useRail = (): [folded: boolean, toggle: () => void] => {
  const [folded, setFolded] = useState(false);

  useEffect(() => {
    setFolded(document.documentElement.dataset.rail !== undefined);
  }, []);

  const toggle = useCallback(() => {
    const next = document.documentElement.dataset.rail === undefined;
    if (next) document.documentElement.dataset.rail = '';
    else delete document.documentElement.dataset.rail;
    try {
      window.localStorage.setItem(RAIL_STORAGE_KEY, next ? '1' : '0');
    } catch {
      // The choice still applies for this visit when storage is blocked.
    }
    setFolded(next);
  }, []);

  return [folded, toggle];
};
