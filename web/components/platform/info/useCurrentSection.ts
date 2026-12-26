import { useEffect, useState } from 'react';

// How far below the top of the window a section counts as reached: the bar of
// the site and some air.
const REACHED = 112;

// Follows which section somebody is reading: the last one whose start has
// passed the top of the window. The last section can be too short to get there,
// so the end of the page counts as well.
export const useCurrentSection = (ids: string[]): string | undefined => {
  const [current, setCurrent] = useState<string>();
  const key = ids.join(' ');

  useEffect(() => {
    const all = key.split(' ');
    let frame = 0;
    const find = () => {
      frame = 0;
      const { scrollHeight } = document.documentElement;
      if (window.scrollY > 0 && window.innerHeight + window.scrollY >= scrollHeight - 2) {
        setCurrent(all[all.length - 1]);
        return;
      }
      const reached = all.filter(id => {
        const section = document.getElementById(id);
        return section && section.getBoundingClientRect().top <= REACHED;
      });
      setCurrent(reached[reached.length - 1]);
    };
    const follow = () => {
      frame = frame || requestAnimationFrame(find);
    };
    find();
    window.addEventListener('scroll', follow, { passive: true });
    // Also when the page gets its styles or its texts change.
    const resized = new ResizeObserver(follow);
    resized.observe(document.body);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener('scroll', follow);
      resized.disconnect();
    };
  }, [key]);

  return current;
};
