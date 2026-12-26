import { useEffect, useRef } from 'react';
import { platformApi } from '../../../services/platform-api';

const EVERY = 30_000;
// Somebody who left the tab open in silence is not watching anymore.
const FORGOTTEN_AFTER = 5 * 60_000;

// Counts the visitor as a viewer for as long as there is something to watch, and
// hears back how many there are.
export const useWatching = (
  handle: string,
  isWatching: boolean,
  isAudible: boolean,
  onViewers: (viewers: number) => void,
) => {
  const audible = useRef(isAudible);
  useEffect(() => {
    audible.current = isAudible;
  }, [isAudible]);

  useEffect(() => {
    if (!isWatching) return undefined;
    let isCurrent = true;
    let hiddenSince = document.hidden ? Date.now() : null;

    const tell = async () => {
      const isForgotten =
        hiddenSince !== null && Date.now() - hiddenSince >= FORGOTTEN_AFTER && !audible.current;
      if (isForgotten) return;
      try {
        const { viewers } = await platformApi.watchChannel(handle);
        if (isCurrent) onViewers(viewers);
      } catch {
        // The next one counts again.
      }
    };
    const onVisibility = () => {
      hiddenSince = document.hidden ? Date.now() : null;
    };

    tell();
    const timer = setInterval(tell, EVERY);
    document.addEventListener('visibilitychange', onVisibility);
    return () => {
      isCurrent = false;
      clearInterval(timer);
      document.removeEventListener('visibilitychange', onVisibility);
    };
  }, [handle, isWatching, onViewers]);
};
