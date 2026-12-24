'use client';

import { useEffect, useRef, useState, type ReactNode } from 'react';
import { cn } from '@/lib/cn';

// Code that is wider than the page fades out on the side where there is more.
export const Scroller = ({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) => {
  const box = useRef<HTMLPreElement>(null);
  const [more, setMore] = useState(false);

  useEffect(() => {
    const pre = box.current;
    if (!pre) return undefined;
    const read = () => setMore(pre.scrollWidth - pre.clientWidth - pre.scrollLeft > 2);
    const observer = new ResizeObserver(read);
    observer.observe(pre);
    pre.addEventListener('scroll', read, { passive: true });
    return () => {
      observer.disconnect();
      pre.removeEventListener('scroll', read);
    };
  }, []);

  return (
    <pre
      ref={box}
      role="region"
      aria-label={label}
      tabIndex={0}
      className={cn(
        className,
        'overflow-x-auto -outline-offset-2 [scrollbar-width:thin]',
        more && '[mask-image:linear-gradient(to_right,#000_calc(100%-3rem),transparent)]',
      )}
    >
      {children}
    </pre>
  );
};
