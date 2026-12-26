import { useCallback, useEffect, useRef, useState } from 'react';
import { atom, useAtom } from 'jotai';

// What was loaded during this visit, by name. Somebody who goes back sees the
// page as it was, at the place where they left it, while it is asked for again.
const loadedAtom = atom<Record<string, unknown>>({});

export type Loaded<T> = {
  // Undefined until there is something to show.
  data: T | undefined;
  // Why there is nothing to show. A refresh that fails leaves the old data.
  error: unknown;
  retry: () => void;
};

// Loads something and keeps it. A name of null means that there is nothing to
// load yet. Refreshes only happen while the page is in view.
export const useLoaded = <T>(
  name: string | null,
  load: () => Promise<T>,
  refreshEvery = 0,
): Loaded<T> => {
  const [loaded, setLoaded] = useAtom(loadedAtom);
  const [failure, setFailure] = useState<{ name: string; error: unknown } | null>(null);
  const latest = useRef(load);
  useEffect(() => {
    latest.current = load;
  });

  const run = useCallback(async () => {
    if (name === null) return;
    try {
      const data = await latest.current();
      setLoaded(all => ({ ...all, [name]: data }));
      setFailure(null);
    } catch (error) {
      setFailure({ name, error });
    }
  }, [name, setLoaded]);

  const retry = useCallback(() => {
    setFailure(null);
    run();
  }, [run]);

  useEffect(() => {
    run();
    if (refreshEvery <= 0) return undefined;
    const refresh = () => {
      if (document.visibilityState === 'visible') run();
    };
    const timer = setInterval(refresh, refreshEvery);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [run, refreshEvery]);

  const data = name === null ? undefined : (loaded[name] as T | undefined);
  return {
    data,
    error: data === undefined && failure?.name === name ? failure.error : undefined,
    retry,
  };
};
