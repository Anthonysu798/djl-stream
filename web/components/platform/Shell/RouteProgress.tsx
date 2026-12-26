import { FC, useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import styles from './RouteProgress.module.scss';

// A line below the top bar while the next page is on its way. The old page stays
// until then, and on a slow connection a click would seem to do nothing.
export const RouteProgress: FC = () => {
  const { events } = useRouter();
  const [isGoing, setIsGoing] = useState(false);

  useEffect(() => {
    const onStart = () => setIsGoing(true);
    const onEnd = () => setIsGoing(false);
    events.on('routeChangeStart', onStart);
    events.on('routeChangeComplete', onEnd);
    events.on('routeChangeError', onEnd);
    return () => {
      events.off('routeChangeStart', onStart);
      events.off('routeChangeComplete', onEnd);
      events.off('routeChangeError', onEnd);
    };
  }, [events]);

  return isGoing ? <div className={styles.progress} aria-hidden="true" /> : null;
};
