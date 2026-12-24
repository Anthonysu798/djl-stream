'use client';

import { motion } from 'motion/react';
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { cn } from '@/lib/cn';

export type Step = { title: string; text: string; visual: ReactNode };

// On a wide screen the picture stays put while the steps scroll past it, and
// shows the step nearest the middle. On a small one each step has its own.
export const Rail = ({ steps }: { steps: Step[] }) => {
  const [active, setActive] = useState(0);
  const items = useRef<(HTMLLIElement | null)[]>([]);
  const last = steps.length - 1;

  // Asked anew on every frame that scrolls, so a jump ends on the right step.
  useEffect(() => {
    let frame = 0;
    const read = () => {
      frame = 0;
      const distances = items.current.map(item => {
        const box = item?.getBoundingClientRect();
        return box ? Math.abs(box.top + box.height / 2 - innerHeight / 2) : Infinity;
      });
      setActive(distances.indexOf(Math.min(...distances)));
    };
    const ask = () => {
      frame ||= requestAnimationFrame(read);
    };
    read();
    addEventListener('scroll', ask, { passive: true });
    addEventListener('resize', ask);
    return () => {
      removeEventListener('scroll', ask);
      removeEventListener('resize', ask);
      cancelAnimationFrame(frame);
    };
  }, []);

  return (
    <div data-steps className="lg:grid lg:grid-cols-[minmax(0,5fr)_minmax(0,8fr)] lg:gap-x-16">
      <ol>
        {steps.map(({ title, text, visual }, i) => {
          const live = i === last && active === last;
          return (
            <li
              key={title}
              ref={node => {
                items.current[i] = node;
              }}
              className="group relative pb-10 pl-14 last:pb-0 md:pl-16 lg:min-h-[44vh]"
            >
              {/* The rail, and the part of it that is behind you. */}
              <span
                aria-hidden="true"
                className={cn(
                  'absolute left-[1.1875rem] w-px bg-line-strong forced-colors:bg-[CanvasText]',
                  i === 0 ? 'top-5' : 'top-0',
                  i === last ? 'h-5' : 'bottom-0',
                )}
              />
              <motion.span
                aria-hidden="true"
                initial={false}
                animate={{ scaleY: active > i ? 1 : 0 }}
                transition={{ duration: 0.45, ease: [0.22, 1, 0.36, 1] }}
                className="absolute top-5 left-[1.1875rem] h-full w-px origin-top bg-text-2 max-lg:hidden"
              />
              <span
                aria-hidden="true"
                className={cn(
                  'absolute top-0 left-0 grid size-10 place-items-center rounded-full font-medium tabular-nums transition-colors duration-280',
                  'bg-raised text-text shadow-[inset_0_0_0_1px_var(--color-line-strong),0_0_0_6px_var(--color-bg)]',
                  'forced-colors:border forced-colors:bg-[Canvas]',
                  i === active && 'forced-colors:lg:border-2 forced-colors:lg:border-[Highlight]',
                  i < active && 'lg:bg-text-2 lg:text-bg',
                  i === active && !live && 'lg:bg-text lg:text-bg',
                  i === last && 'max-lg:bg-live max-lg:text-on-live',
                  live && 'lg:bg-live lg:text-on-live',
                )}
              >
                {i + 1}
              </span>
              <div
                data-step-words
                className={cn(
                  'transition-opacity duration-280',
                  i !== active && 'lg:opacity-70 lg:group-hover:opacity-100',
                )}
              >
                <h3 className="text-2xl leading-10 tracking-[-0.02em] lg:text-[1.75rem]">
                  {title}
                </h3>
                <p className="mt-2 max-w-md text-text-2 lg:text-[1.0625rem]">{text}</p>
              </div>
              <div data-step-own className="relative mt-6 -ml-14 md:ml-0 lg:hidden">
                {visual}
              </div>
            </li>
          );
        })}
      </ol>
      <div data-step-shared className="max-lg:hidden">
        <div className="sticky top-[calc(50vh-15rem)] grid h-[30rem]">
          {steps.map(({ title, visual }, i) => (
            <motion.div
              key={title}
              inert={i !== active}
              initial={false}
              animate={{
                opacity: i === active ? 1 : 0,
                y: i === active ? 0 : i < active ? -16 : 16,
              }}
              transition={{ duration: i === active ? 0.4 : 0.18, ease: [0.22, 1, 0.36, 1] }}
              className="grid content-center [grid-area:1/1]"
            >
              {visual}
            </motion.div>
          ))}
        </div>
      </div>
    </div>
  );
};
