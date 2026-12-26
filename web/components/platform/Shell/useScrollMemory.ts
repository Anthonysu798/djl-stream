import { useEffect, useRef } from 'react';
import { useRouter } from 'next/router';

const PREFIX = 'djl-scroll:';
const TRIES = 10;

// The router gives every entry of the history a key of its own.
const currentKey = (): string | undefined => window.history.state?.key;

const remember = (key: string | undefined) => {
  if (!key) return;
  try {
    window.sessionStorage.setItem(PREFIX + key, String(Math.round(window.scrollY)));
  } catch {
    // Without storage "back" starts at the top.
  }
};

const recall = (key: string): number => {
  try {
    return Number(window.sessionStorage.getItem(PREFIX + key)) || 0;
  } catch {
    return 0;
  }
};

// Goes back to where somebody was in a list, not only to the list. The browser
// tries this itself, but before the page is there.
export const useScrollMemory = () => {
  const { events } = useRouter();
  const here = useRef<string>(undefined);
  const returnedTo = useRef<string>(undefined);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    here.current = currentKey();

    const onPop = () => {
      remember(here.current);
      returnedTo.current = currentKey();
    };
    const onStart = () => {
      clearTimeout(timer);
      if (!returnedTo.current) remember(here.current);
    };
    const onComplete = () => {
      const key = currentKey();
      const isReturn = key !== undefined && key === returnedTo.current;
      here.current = key;
      returnedTo.current = undefined;
      const top = isReturn ? recall(key) : 0;
      if (top === 0) return;
      let tries = 0;
      const attempt = () => {
        window.scrollTo({ top, behavior: 'instant' });
        tries += 1;
        // The page can still be too short, until its lists are there.
        if (Math.abs(window.scrollY - top) > 1 && tries < TRIES) timer = setTimeout(attempt, 100);
      };
      attempt();
    };

    // Before the router hears of it.
    window.addEventListener('popstate', onPop, true);
    events.on('routeChangeStart', onStart);
    events.on('routeChangeComplete', onComplete);
    return () => {
      clearTimeout(timer);
      window.removeEventListener('popstate', onPop, true);
      events.off('routeChangeStart', onStart);
      events.off('routeChangeComplete', onComplete);
    };
  }, [events]);
};
