import { RefObject, useEffect, useState } from 'react';

// Whether an element can be seen. True where the browser can't tell.
export const useInView = (element: RefObject<Element | null>, margin = '0px'): boolean => {
  const [inView, setInView] = useState(false);
  useEffect(() => {
    if (!element.current || typeof IntersectionObserver === 'undefined') {
      setInView(true);
      return undefined;
    }
    const observer = new IntersectionObserver(
      entries => setInView(entries[entries.length - 1].isIntersecting),
      { rootMargin: margin },
    );
    observer.observe(element.current);
    return () => observer.disconnect();
  }, [element, margin]);
  return inView;
};
