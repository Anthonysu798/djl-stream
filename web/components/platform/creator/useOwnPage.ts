import { useEffect, useState } from 'react';
import { ChannelPage } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';

const ASK_EVERY = 20_000;

// The own channel the way visitors get it, asked for again now and then.
export const useOwnPage = (username: string, startedAt: string): ChannelPage | null => {
  const [page, setPage] = useState<ChannelPage | null>(null);

  useEffect(() => {
    let isCurrent = true;
    const load = () => {
      platformApi
        .getChannel(username)
        .then(answer => isCurrent && setPage(answer))
        .catch(() => undefined);
    };
    load();
    const timer = setInterval(load, ASK_EVERY);
    return () => {
      isCurrent = false;
      clearInterval(timer);
    };
  }, [username, startedAt]);

  return page;
};
