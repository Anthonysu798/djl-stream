import { useCallback, useEffect, useState } from 'react';
import { ChannelCard } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { useSession } from '../session';

const REFRESH_EVERY = 30_000;
const MOST = 24;

// The list of channels is not shown below this width, see Rail.module.scss.
const NARROW = '(width <= 768px)';

export const FOLLOWS_CHANGED = 'djl-follows-changed';

export type ChannelLists = {
  followed: ChannelCard[];
  live: ChannelCard[];
  known: boolean;
};

const settle = async (list: Promise<{ channels: ChannelCard[] }>) =>
  list.then(({ channels }) => channels).catch(() => null);

// The channels in the rail. They are asked for again while the page is in view.
export const useChannelLists = (): ChannelLists => {
  const { account, known: sessionKnown } = useSession();
  const [lists, setLists] = useState<ChannelLists>({ followed: [], live: [], known: false });
  const accountId = account?.id;

  const load = useCallback(async () => {
    if (window.matchMedia?.(NARROW).matches) return;
    const [followed, live] = await Promise.all([
      accountId ? settle(platformApi.getFollowedChannels()) : [],
      settle(platformApi.getChannels({ state: 'live', limit: MOST })),
    ]);
    // Keep the old list where the new one could not be had.
    setLists(before => ({
      followed: followed ?? before.followed,
      live: live ?? before.live,
      // Nobody can say that nobody is live as long as the server doesn't answer.
      known: before.known || live !== null,
    }));
  }, [accountId]);

  useEffect(() => {
    if (!sessionKnown) return undefined;
    load();
    const refresh = () => {
      if (document.visibilityState === 'visible') load();
    };
    const timer = setInterval(refresh, REFRESH_EVERY);
    document.addEventListener('visibilitychange', refresh);
    // A follow or unfollow shows at once.
    window.addEventListener(FOLLOWS_CHANGED, load);
    return () => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
      window.removeEventListener(FOLLOWS_CHANGED, load);
    };
  }, [load, sessionKnown]);

  return lists;
};

// Tell the rail that a channel was followed or unfollowed.
export const announceFollowChange = () => window.dispatchEvent(new Event(FOLLOWS_CHANGED));
