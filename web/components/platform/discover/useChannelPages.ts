import { useCallback, useEffect, useRef, useState } from 'react';
import { atom, useAtom } from 'jotai';
import { ChannelCard } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';

export const PAGE_SIZE = 24;
// The longest page the server sends.
const LONGEST_PAGE = 60;

// For how long a list is shown again as it was. Afterwards too many of its
// channels have stopped.
const KEEP_FOR = 3 * 60_000;

export type ChannelFilter = {
  category?: string;
  language?: string;
  sort: 'viewers' | 'recent';
};

type Pages = {
  channels: ChannelCard[];
  total: number;
  // How many the server has sent, which is more than there are to show when the
  // order changed between two pages.
  fetched: number;
  at: number;
};

const pagesAtom = atom<Record<string, Pages>>({});

export const addPage = (before: ChannelCard[], page: ChannelCard[]) => {
  const known = new Set(before.map(({ handle }) => handle));
  return [...before, ...page.filter(({ handle }) => !known.has(handle))];
};

// The live channels that match, one page at a time.
export const useChannelPages = (filter: ChannelFilter | null) => {
  const [all, setAll] = useAtom(pagesAtom);
  const [failure, setFailure] = useState<{ name: string; error: unknown } | null>(null);
  const [growing, setGrowing] = useState<string | null>(null);
  const { category, language, sort } = filter ?? {};
  const name = sort ? [category, language, sort].join('|') : null;
  const pages = name ? all[name] : undefined;

  const loadPage = useCallback(
    async (before?: Pages, limit = PAGE_SIZE) => {
      if (!name) return;
      try {
        const offset = before?.fetched ?? 0;
        const { channels, total } = await platformApi.getChannels({
          category,
          language,
          sort,
          state: 'live',
          offset,
          limit,
        });
        const next = {
          channels: addPage(before?.channels ?? [], channels),
          // An empty page is the end, whatever the count was before.
          total: channels.length === 0 ? offset : total,
          fetched: offset + channels.length,
          at: Date.now(),
        };
        setAll(known => ({ ...known, [name]: next }));
        setFailure(null);
      } catch (error) {
        setFailure({ name, error });
      }
    },
    [name, category, language, sort, setAll],
  );

  // Asks when the list changes, and when somebody comes back to an old one. A list
  // that was shown a moment ago stays as it is, and one that is asked for again
  // stays about as long as it was, so that nobody loses their place.
  const latest = useRef(pages);
  useEffect(() => {
    latest.current = pages;
  });
  useEffect(() => {
    const refresh = () => {
      const { at = 0, fetched = 0 } = latest.current ?? {};
      if (Date.now() - at < KEEP_FOR) return;
      loadPage(undefined, Math.min(LONGEST_PAGE, Math.max(PAGE_SIZE, fetched)));
    };
    const onVisible = () => {
      if (document.visibilityState === 'visible') refresh();
    };
    refresh();
    document.addEventListener('visibilitychange', onVisible);
    return () => document.removeEventListener('visibilitychange', onVisible);
  }, [loadPage]);

  const loadMore = async () => {
    setGrowing(name);
    await loadPage(pages);
    setGrowing(null);
  };

  return {
    channels: pages?.channels,
    total: pages?.total ?? 0,
    hasMore: pages !== undefined && pages.fetched < pages.total,
    // Not the list that was chosen meanwhile.
    loadingMore: growing !== null && growing === name,
    loadMore,
    error: failure?.name === name ? failure.error : undefined,
    retry: () => {
      setFailure(null);
      loadPage(pages);
    },
  };
};
