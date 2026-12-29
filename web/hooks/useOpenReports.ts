import { useEffect, useState } from 'react';
import { platformApi } from '../services/platform-api';

// How often the sidebar looks for something new.
const POLL_INTERVAL = 60_000;

// Sent to the window when a report was handled.
export const REPORTS_CHANGED_EVENT = 'djl-reports-changed';
// Sent to the window when a copyright notice came or was handled.
export const NOTICES_CHANGED_EVENT = 'djl-notices-changed';

// Counts what waits for the operator. It is silent: a badge is a hint, and no place
// for errors. count must not change.
const useOpenCount = (count: () => Promise<number>, changedEvent: string): number => {
  const [open, setOpen] = useState(0);

  useEffect(() => {
    let isOver = false;
    const load = () =>
      count()
        .then(total => {
          if (!isOver) setOpen(total);
        })
        .catch(() => undefined);

    load();
    const interval = setInterval(load, POLL_INTERVAL);
    window.addEventListener(changedEvent, load);
    return () => {
      isOver = true;
      clearInterval(interval);
      window.removeEventListener(changedEvent, load);
    };
  }, [count, changedEvent]);

  return open;
};

const countReports = () => platformApi.countPlatformReports().then(({ total }) => total);
const countNotices = () => platformApi.countCopyrightNotices().then(({ open }) => open);

// How many reports wait for the operator.
export const useOpenReportCount = () => useOpenCount(countReports, REPORTS_CHANGED_EVENT);

// How many copyright notices do.
export const useOpenNoticeCount = () => useOpenCount(countNotices, NOTICES_CHANGED_EVENT);
