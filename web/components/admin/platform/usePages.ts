import { useCallback, useEffect, useRef, useState } from 'react';
import { noticeSignedOut } from './usePlatformRequest';

export type Loaded<T> = { total: number; rows: T[] };

// A list that the server hands out in pages. ask can change on every render.
export const usePages = <T>(
  ask: (query: { offset: number; limit: number }) => Promise<Loaded<T>>,
  pageSize: number,
) => {
  const [rows, setRows] = useState<T[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [isLoading, setIsLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const latest = useRef(0);
  const current = useRef(ask);
  useEffect(() => {
    current.current = ask;
  });

  const load = useCallback(async () => {
    latest.current += 1;
    const mine = latest.current;
    setIsLoading(true);
    try {
      const answer = await current.current({ offset: (page - 1) * pageSize, limit: pageSize });
      if (mine !== latest.current) return;
      setFailed(false);
      setTotal(answer.total);
      // The last row of a page can leave it, and take the page with it.
      const lastPage = Math.max(1, Math.ceil(answer.total / pageSize));
      if (page > lastPage) {
        // What was on it is gone, and the other page is still to come.
        setRows([]);
        setPage(lastPage);
        return;
      }
      setRows(answer.rows);
    } catch (error) {
      if (mine !== latest.current) return;
      noticeSignedOut(error);
      setFailed(true);
      setRows([]);
    }
    setIsLoading(false);
  }, [page, pageSize]);

  useEffect(() => {
    load();
  }, [load]);

  return {
    rows,
    isLoading,
    failed,
    load,
    pagination: {
      current: page,
      pageSize,
      total,
      showSizeChanger: false,
      hideOnSinglePage: true,
      onChange: setPage,
    },
  };
};
