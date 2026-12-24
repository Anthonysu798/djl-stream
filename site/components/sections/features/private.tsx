'use client';

import { ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { useId, useRef, useState, type FormEvent } from 'react';
import { flushSync } from 'react-dom';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { cn } from '@/lib/cn';
import { asset } from '@/lib/site';
import { Picture } from '../control-room/picture';

const PASSWORD = 'lamplight';

const fade = {
  initial: { opacity: 0 },
  animate: { opacity: 1 },
  exit: { opacity: 0 },
  transition: { duration: 0.24 },
};

type Way = 'password' | 'link';

// The page that visitors of a private stream get, with its own words.
export const Private = () => {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const again = useRef<HTMLButtonElement>(null);
  const [draft, setDraft] = useState('');
  const [shown, setShown] = useState(false);
  const [problem, setProblem] = useState('');
  const [way, setWay] = useState<Way | null>(null);

  const enter = (by: Way) => {
    flushSync(() => {
      setWay(by);
      setDraft('');
      setProblem('');
      setShown(false);
    });
    again.current?.focus({ preventScroll: true });
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (draft === PASSWORD) {
      enter('password');
      return;
    }
    setProblem(draft.trim() ? 'That is not the password. Try again.' : 'Enter the password');
    input.current?.focus({ preventScroll: true });
    input.current?.select();
  };

  const leave = () => {
    flushSync(() => setWay(null));
    input.current?.focus({ preventScroll: true });
  };

  return (
    <div className="flex flex-1 flex-col gap-4">
      <div className="relative grid min-h-[20.5rem] flex-1 grid-cols-[minmax(0,1fr)] overflow-hidden rounded-control bg-bg shadow-[inset_0_0_0_1px_var(--color-line)]">
        <AnimatePresence initial={false}>
          {way ? (
            <motion.div key="stream" {...fade} className="relative [grid-area:1/1]">
              <Picture playing={false} />
              <div className="absolute inset-x-0 top-0 flex items-center gap-3 bg-linear-to-b from-[rgb(10_9_8/88%)] to-transparent p-4 pb-12">
                <p className="font-semibold">Lamplight Radio</p>
                <LiveBadge live />
              </div>
            </motion.div>
          ) : (
            <motion.div
              key="page"
              {...fade}
              className="relative grid grid-cols-[minmax(0,20rem)] place-content-center p-5 [grid-area:1/1]"
            >
              <span
                aria-hidden="true"
                className="dots absolute inset-0 [mask-image:radial-gradient(ellipse_70%_80%_at_50%_0,#000,transparent)]"
              />
              <form data-idle noValidate onSubmit={submit} className="relative">
                <div className="flex flex-wrap items-center gap-x-2.5 gap-y-2 sm:gap-x-3">
                  <img src={asset('/img/mark.png')} alt="" width={36} height={28} loading="lazy" />
                  <p className="text-lg leading-tight font-semibold tracking-[-0.01em] sm:text-xl">
                    Lamplight Radio
                  </p>
                  <LiveBadge live />
                </div>
                <p className="mt-2.5 text-[0.9375rem] leading-snug text-text-2">
                  This stream is private. Enter the password to watch.
                </p>
                <label htmlFor={id} className="mt-4 mb-1.5 block text-[0.875rem] font-medium">
                  Password
                </label>
                <div
                  className={cn(
                    'flex items-center rounded-control bg-raised pr-1 has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-text',
                    problem
                      ? 'shadow-[inset_0_0_0_1px_var(--color-error)]'
                      : 'shadow-[inset_0_0_0_1px_var(--color-line-strong)]',
                  )}
                >
                  {/* Not a password field, so that browsers don't offer to fill
                      in or save one for this page. */}
                  <input
                    ref={input}
                    id={id}
                    type="text"
                    value={draft}
                    onChange={event => {
                      setDraft(event.target.value);
                      setProblem('');
                    }}
                    aria-invalid={!!problem}
                    aria-describedby={`${id}-problem ${id}-hint`}
                    autoComplete="off"
                    autoCapitalize="none"
                    spellCheck={false}
                    enterKeyHint="go"
                    className={cn(
                      'h-11 min-w-0 flex-1 bg-transparent px-3.5 text-base outline-none',
                      !shown && '[-webkit-text-security:disc]',
                    )}
                  />
                  <button
                    type="button"
                    aria-label="Show the password"
                    aria-pressed={shown}
                    onClick={() => setShown(!shown)}
                    className="grid size-11 place-items-center rounded-full text-text-2 transition-colors duration-150 hover:bg-wash hover:text-text md:size-9"
                  >
                    <Icon icon={shown ? ViewIcon : ViewOffSlashIcon} />
                  </button>
                </div>
                <p
                  id={`${id}-problem`}
                  role="alert"
                  className="min-h-6 pt-1 text-[0.8125rem] text-error"
                >
                  {problem}
                </p>
                <Button type="submit" className="mt-1.5 w-full">
                  Watch
                </Button>
              </form>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
      <div className="flex min-h-11 flex-wrap items-center justify-between gap-x-4 text-[0.875rem] text-text-2">
        <p id={`${id}-hint`} aria-live="polite">
          {way === null && (
            <>
              In this demo the password is <span className="font-medium text-text">{PASSWORD}</span>
              .
            </>
          )}
          {way === 'password' && 'The browser is remembered for 30 days.'}
          {way === 'link' && 'A guest link opens the stream without the password.'}
        </p>
        <button
          ref={again}
          data-script
          type="button"
          onClick={() => (way ? leave() : enter('link'))}
          className="min-h-11 font-medium text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
        >
          {way ? 'Start over' : 'Open a guest link'}
        </button>
      </div>
    </div>
  );
};
