import { useCallback, useEffect, useRef, useState } from 'react';
import { ChannelPage, ChannelViewer } from '../../../interfaces/platform';
import { platformApi, PlatformApiError } from '../../../services/platform-api';

const REFRESH_EVERY = 30_000;
// While the picture stands still. Somebody waits for the answer then.
const REFRESH_WHILE_WAITING = 5_000;

export type ChannelState = {
  // Undefined until the server has answered.
  page: ChannelPage | undefined;
  // Why there is nothing to show.
  error: unknown;
  reload: () => void;
  // Takes over what following or unfollowing answered.
  setViewer: (viewer: ChannelViewer) => void;
  setViewers: (viewers: number) => void;
  // The video has stopped, or goes on.
  setIsStalled: (isStalled: boolean) => void;
};

const isGone = (error: unknown) => error instanceof PlatformApiError && error.status === 404;

// The page of a channel. It is asked for again while somebody looks at it, so
// that the start and the end of a stream show without a reload.
export const useChannel = (handle: string, accountId: string | undefined): ChannelState => {
  const [page, setPage] = useState<ChannelPage>();
  const [error, setError] = useState<unknown>();
  const [isStalled, setIsStalled] = useState(false);
  const isWaiting = isStalled || !!page?.reconnecting;
  // Counts what the visitor did that an answer on its way knows nothing about:
  // following, or signing in as somebody else. Such an answer is thrown away.
  const actions = useRef(0);
  // At which count the request that is under way was made. A slow server is not
  // asked the same again before it has answered.
  const underWay = useRef<number | null>(null);

  const load = useCallback(async () => {
    const mine = actions.current;
    if (underWay.current === mine) return;
    underWay.current = mine;
    try {
      const answer = await platformApi.getChannel(handle);
      if (mine !== actions.current) return;
      setPage(answer);
      setError(undefined);
    } catch (reason) {
      if (mine !== actions.current) return;
      setError(reason);
      // Without a connection the last answer is better than none.
      if (isGone(reason)) setPage(undefined);
    } finally {
      if (underWay.current === mine) underWay.current = null;
    }
  }, [handle]);

  // Again for somebody who signs in or out here: the answer says what they are
  // to the channel.
  useEffect(() => {
    load();
    return () => {
      actions.current += 1;
    };
  }, [load, accountId]);

  // Why it stopped is asked at once.
  useEffect(() => {
    if (isStalled) load();
  }, [isStalled, load]);

  useEffect(() => {
    // Somebody can also listen without looking, and the player only goes on once
    // it is known that the creator is back.
    const refresh = () => {
      if (isWaiting || document.visibilityState === 'visible') load();
    };
    const timer = setInterval(refresh, isWaiting ? REFRESH_WHILE_WAITING : REFRESH_EVERY);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [load, isWaiting]);

  const reload = useCallback(() => {
    setError(undefined);
    load();
  }, [load]);

  const setViewer = useCallback((viewer: ChannelViewer) => {
    // An answer on its way may still say the opposite.
    actions.current += 1;
    setPage(current => {
      if (!current) return current;
      const change = Number(viewer.isFollowing) - Number(current.viewer.isFollowing);
      const { channel } = current;
      return {
        ...current,
        viewer,
        channel: { ...channel, followerCount: Math.max(0, channel.followerCount + change) },
      };
    });
  }, []);

  const setViewers = useCallback(
    (viewers: number) =>
      setPage(current => current && { ...current, channel: { ...current.channel, viewers } }),
    [],
  );

  return { page, error: page ? undefined : error, reload, setViewer, setViewers, setIsStalled };
};
