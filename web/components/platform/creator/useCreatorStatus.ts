import { useCallback, useEffect, useRef, useState } from 'react';
import { CreatorStatus } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { useSession } from '../session';

const ASK_EVERY = 3000;

export type CreatorStatusState = {
  // Null until the server has answered.
  status: CreatorStatus | null;
  // Why the server did not answer the last time. The status may be old then.
  error: unknown;
  refresh: () => Promise<void>;
};

// How the own stream is doing, asked for again every few seconds while the page
// is in view.
export const useCreatorStatus = (): CreatorStatusState => {
  const session = useSession();
  const [status, setStatus] = useState<CreatorStatus | null>(null);
  const [error, setError] = useState<unknown>(null);

  // The latest session without starting the timer again whenever it changes.
  const latest = useRef(session);
  useEffect(() => {
    latest.current = session;
  });

  // An answer that was overtaken says how things were before, like that a stream
  // still runs which was ended in the meantime.
  const turn = useRef(0);

  const refresh = useCallback(async () => {
    turn.current += 1;
    const mine = turn.current;
    try {
      const next = await platformApi.getCreatorStatus();
      if (mine !== turn.current) return;
      setStatus(next);
      setError(null);
      // The top bar and the menu say whether somebody is live, too.
      if (next.isLive !== latest.current.isLive) latest.current.refresh();
    } catch (problem) {
      if (mine !== turn.current) return;
      setError(problem);
      if (problem instanceof PlatformApiError && problem.status === 401) latest.current.refresh();
    }
  }, []);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout>;
    let isStopped = false;

    // Asks again only after an answer, so that a slow server is not flooded.
    const run = async () => {
      clearTimeout(timer);
      if (document.visibilityState === 'visible') await refresh();
      if (!isStopped) {
        clearTimeout(timer);
        timer = setTimeout(run, ASK_EVERY);
      }
    };
    const onVisible = () => {
      if (document.visibilityState === 'visible') run();
    };

    run();
    document.addEventListener('visibilitychange', onVisible);
    return () => {
      isStopped = true;
      clearTimeout(timer);
      document.removeEventListener('visibilitychange', onVisible);
    };
  }, [refresh]);

  return { status, error, refresh };
};
