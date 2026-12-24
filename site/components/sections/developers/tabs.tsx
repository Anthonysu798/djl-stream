'use client';

import { motion } from 'motion/react';
import { useId, useRef, useState, type KeyboardEvent, type ReactNode } from 'react';
import { cn } from '@/lib/cn';

export type Tab = { id: string; label: string; panel: ReactNode };

type Props = { label: string; tabs: Tab[]; className?: string; listClassName?: string };

// The panels share one grid cell, so the page doesn't jump when a taller one
// opens. Without JavaScript they are all shown, one under the other.
export const Tabs = ({ label, tabs, className, listClassName }: Props) => {
  const id = useId();
  const [active, setActive] = useState(0);
  const buttons = useRef<(HTMLButtonElement | null)[]>([]);

  const onKeyDown = (event: KeyboardEvent) => {
    const last = tabs.length - 1;
    const next = {
      ArrowRight: active === last ? 0 : active + 1,
      ArrowLeft: active === 0 ? last : active - 1,
      Home: 0,
      End: last,
    }[event.key];
    if (next === undefined) return;
    event.preventDefault();
    setActive(next);
    buttons.current[next]?.focus();
  };

  return (
    <div className={className}>
      <noscript>
        <style>
          {
            '[data-tabs]{display:none!important}[data-tab-panel]{visibility:visible!important;opacity:1!important;grid-area:auto!important}[data-tab-panel]+[data-tab-panel]{margin-top:1rem}'
          }
        </style>
      </noscript>
      <div
        data-tabs
        role="tablist"
        aria-label={label}
        onKeyDown={onKeyDown}
        className={cn('flex flex-wrap gap-1', listClassName)}
      >
        {tabs.map((tab, i) => (
          <button
            key={tab.id}
            ref={node => {
              buttons.current[i] = node;
            }}
            type="button"
            role="tab"
            id={`${id}-${tab.id}`}
            aria-selected={i === active}
            aria-controls={`${id}-${tab.id}-panel`}
            tabIndex={i === active ? 0 : -1}
            onClick={() => setActive(i)}
            className={cn(
              'relative isolate h-11 rounded-full px-4 text-[0.9375rem] font-medium transition-colors duration-150 md:h-9',
              i === active ? 'text-text' : 'text-text-2 hover:text-text',
            )}
          >
            {i === active && (
              <motion.span
                layoutId={`${id}-pill`}
                transition={{ type: 'spring', duration: 0.32, bounce: 0 }}
                className="absolute inset-0 -z-10 rounded-full bg-raised shadow-[inset_0_0_0_1px_var(--color-line)]"
              />
            )}
            {tab.label}
          </button>
        ))}
      </div>
      <div className="grid grid-cols-[minmax(0,1fr)]">
        {tabs.map((tab, i) => (
          <div
            key={tab.id}
            data-tab-panel
            role="tabpanel"
            id={`${id}-${tab.id}-panel`}
            aria-labelledby={`${id}-${tab.id}`}
            className={cn(
              'transition-opacity duration-200 [grid-area:1/1]',
              i === active ? 'opacity-100' : 'invisible opacity-0',
            )}
          >
            {tab.panel}
          </div>
        ))}
      </div>
    </div>
  );
};
