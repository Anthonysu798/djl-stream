import { useEffect, useRef } from 'react';

type CloseWatcher = { onclose: (() => void) | null; destroy: () => void };

// Lets the back button of a phone close what lies over the page, where it would
// leave the page otherwise. Browsers that do not know it go on as before. Keyboards
// are left out, because Escape would count as well, also within a list that is open.
export const useBackToClose = (isOpen: boolean, close: () => void) => {
  const latest = useRef(close);
  useEffect(() => {
    latest.current = close;
  });

  useEffect(() => {
    const { CloseWatcher } = window as unknown as { CloseWatcher?: new () => CloseWatcher };
    if (!isOpen || !CloseWatcher || !window.matchMedia('(pointer: coarse)').matches) {
      return undefined;
    }
    const watcher = new CloseWatcher();
    watcher.onclose = () => latest.current();
    return () => {
      watcher.onclose = null;
      watcher.destroy();
    };
  }, [isOpen]);
};
