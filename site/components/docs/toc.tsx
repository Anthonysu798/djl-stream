'use client';

import { ArrowDown01Icon } from '@hugeicons/core-free-icons';
import { useEffect, useRef, useState } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import type { Heading } from '@/lib/docs/content';

const Links = ({
  headings,
  active,
  onPick,
}: {
  headings: Heading[];
  active?: string;
  onPick?: (id: string) => void;
}) => (
  <ul>
    {headings.map(({ id, text, depth }) => (
      <li key={id}>
        <a
          href={`#${id}`}
          aria-current={active === id ? 'location' : undefined}
          onClick={() => onPick?.(id)}
          className={cn(
            'flex min-h-11 items-center py-1.5 text-sm leading-snug text-text-2 transition-colors duration-150 hover:text-text xl:min-h-8',
            depth > 2 && 'pl-4',
            active === id && 'font-medium text-text',
          )}
        >
          {text}
        </a>
      </li>
    ))}
  </ul>
);

// Marks the section being read. The line that a heading has to pass moves down
// the window near the end of the page, so that the last sections get a turn.
export const Toc = ({ headings }: { headings: Heading[] }) => {
  const [active, setActive] = useState(headings[0]?.id);
  // A picked entry stays marked until the reader scrolls on their own.
  const picked = useRef(false);

  useEffect(() => {
    const targets = headings.flatMap(({ id }) => document.getElementById(id) ?? []);
    let frame = 0;
    const update = () => {
      frame = 0;
      if (picked.current) return;
      const { innerHeight, scrollY } = window;
      const end = Math.max(1, document.documentElement.scrollHeight - innerHeight);
      const stretch = Math.min(end, innerHeight);
      const near = Math.max(0, (scrollY - end + stretch) / stretch);
      const line = 140 + near * Math.max(0, innerHeight - 140);
      const passed = targets.filter(target => target.getBoundingClientRect().top <= line);
      setActive((passed[passed.length - 1] ?? targets[0])?.id);
    };
    const onScroll = () => {
      frame ||= requestAnimationFrame(update);
    };
    const release = () => {
      picked.current = false;
    };
    update();
    window.addEventListener('scroll', onScroll, { passive: true });
    window.addEventListener('resize', onScroll);
    window.addEventListener('wheel', release, { passive: true });
    window.addEventListener('touchmove', release, { passive: true });
    window.addEventListener('keydown', release);
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener('scroll', onScroll);
      window.removeEventListener('resize', onScroll);
      window.removeEventListener('wheel', release);
      window.removeEventListener('touchmove', release);
      window.removeEventListener('keydown', release);
    };
  }, [headings]);

  return (
    <nav aria-labelledby="toc-title">
      <p id="toc-title" className="mb-1.5 text-[0.8125rem] font-medium text-text-3">
        On this page
      </p>
      <Links
        headings={headings}
        active={active}
        onPick={id => {
          picked.current = true;
          setActive(id);
        }}
      />
    </nav>
  );
};

export const TocDisclosure = ({ headings }: { headings: Heading[] }) => (
  <details className="group mt-6 rounded-control bg-surface shadow-[inset_0_0_0_1px_var(--color-line)]">
    <summary className="flex min-h-11 list-none items-center justify-between rounded-control px-4 text-[0.9375rem] font-medium [&::-webkit-details-marker]:hidden">
      On this page
      <Icon
        icon={ArrowDown01Icon}
        className="text-text-2 transition-transform duration-150 group-open:rotate-180"
      />
    </summary>
    <nav aria-label="On this page" className="px-4 pb-2">
      <Links headings={headings} />
    </nav>
  </details>
);
