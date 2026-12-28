import { useEffect, useState } from 'react';
import { platformApi } from '../services/platform-api';

// How often the sidebar looks for new reports.
const POLL_INTERVAL = 60_000;

// Sent to the window when a report was handled.
export const REPORTS_CHANGED_EVENT = 'djl-reports-changed';

// How many reports wait for the operator. It is silent: a badge is a hint, and no
// place for errors.
export const useOpenReportCount = (): number => {
  const [count, setCount] = useState(0);

  useEffect(() => {
    let isOver = false;
    const load = () =>
      platformApi
        .countPlatformReports()
        .then(({ total }) => {
          if (!isOver) setCount(total);
        })
        .catch(() => undefined);

    load();
    const interval = setInterval(load, POLL_INTERVAL);
    window.addEventListener(REPORTS_CHANGED_EVENT, load);
    return () => {
      isOver = true;
      clearInterval(interval);
      window.removeEventListener(REPORTS_CHANGED_EVENT, load);
    };
  }, []);

  return count;
};
