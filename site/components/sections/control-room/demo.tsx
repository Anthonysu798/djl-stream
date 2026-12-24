'use client';

import { motion } from 'motion/react';
import { useCallback, useEffect, useReducer, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { ButtonLink } from '@/components/ui/button';
import { cn } from '@/lib/cn';
import { Admin } from './admin';
import { Checklist } from './checklist';
import { initial, isOnAir, reduce, YOU, type Step } from './state';
import { Software } from './software';
import { Viewer } from './viewer';

type Side = 'viewer' | 'admin';

const sides: { id: Side; label: string }[] = [
  { id: 'viewer', label: 'Viewer page' },
  { id: 'admin', label: 'Admin' },
];

const Caption = ({ title, address }: { title: string; address: string }) => (
  <div className="mb-3 flex items-baseline justify-between gap-3 max-lg:sr-only">
    <h3 className="text-[0.9375rem]">{title}</h3>
    <p className="truncate text-[0.8125rem] text-text-3">{address}</p>
  </div>
);

export const Demo = () => {
  const [state, dispatch] = useReducer(reduce, initial);
  const [side, setSide] = useState<Side>('viewer');
  const [cue, setCue] = useState<Step | null>(null);
  const timers = useRef<ReturnType<typeof setTimeout>[]>([]);
  const chatInput = useRef<HTMLInputElement>(null);
  const messageList = useRef<HTMLDivElement>(null);
  const cutButton = useRef<HTMLButtonElement>(null);
  const streamButton = useRef<HTMLButtonElement>(null);
  const endButton = useRef<HTMLButtonElement>(null);
  const againButton = useRef<HTMLButtonElement>(null);
  const finished = state.done.length === 4;

  const later = useCallback((wait: number, run: () => void) => {
    timers.current.push(setTimeout(run, wait));
  }, []);
  const stopTimers = useCallback(() => {
    timers.current.forEach(clearTimeout);
    timers.current = [];
  }, []);

  useEffect(() => {
    dispatch({ type: 'opened', at: Date.now() });
    return stopTimers;
  }, [stopTimers]);

  useEffect(() => {
    if (!cue) return undefined;
    const timer = setTimeout(() => setCue(null), 1800);
    return () => clearTimeout(timer);
  }, [cue]);

  const send = (text: string) => {
    if (!state.done.includes('send')) {
      later(1600, () =>
        dispatch({ type: 'said', author: 'Marlow', text: `hey ${YOU}, good to see you here` }),
      );
    }
    dispatch({ type: 'said', author: YOU, text });
  };

  const start = () => {
    stopTimers();
    dispatch({ type: 'started', at: Date.now() });
    later(1200, () => dispatch({ type: 'joined', watching: 2 }));
    later(2200, () => dispatch({ type: 'joined', watching: 4 }));
    later(3200, () => dispatch({ type: 'measured' }));
  };

  const toggleSoftware = () => {
    if (state.phase === 'off') {
      start();
      return;
    }
    stopTimers();
    dispatch({ type: 'stopped' });
  };

  const cut = () => {
    dispatch({ type: 'lost' });
    later(1300, () => dispatch({ type: 'ranDry' }));
    later(5000, () => dispatch({ type: 'connected' }));
    later(6800, () => dispatch({ type: 'returned' }));
  };

  // The button that was pressed goes away, so the keyboard moves on to the one
  // that takes the stream back.
  const end = () => {
    stopTimers();
    flushSync(() => dispatch({ type: 'ended' }));
    againButton.current?.focus({ preventScroll: true });
  };

  const allow = () => {
    dispatch({ type: 'allowed' });
    later(1600, () => {
      const here = document.activeElement === againButton.current;
      flushSync(start);
      if (here) endButton.current?.focus({ preventScroll: true });
    });
  };

  const startOver = () => {
    stopTimers();
    setCue(null);
    setSide('viewer');
    dispatch({ type: 'reset', at: Date.now() });
  };

  const goTo = (step: Step) => {
    // Chat is closed off air, so the way to a message is to start the stream.
    const wanted = (step === 'send' || step === 'cut') && !isOnAir(state) ? 'restart' : step;
    flushSync(() => {
      setSide(wanted === 'send' || wanted === 'cut' ? 'viewer' : 'admin');
      setCue(wanted);
    });
    if (wanted === 'send') chatInput.current?.focus();
    if (wanted === 'cut') cutButton.current?.focus();
    if (wanted === 'restart')
      (endButton.current ?? againButton.current ?? streamButton.current)?.focus();
    if (wanted === 'hide') {
      const buttons = messageList.current?.querySelectorAll<HTMLElement>('[data-hide]') ?? [];
      const spam = [...buttons].find(button => button.ariaLabel?.includes('win-big-now'));
      (spam ?? buttons[0] ?? messageList.current)?.focus();
    }
  };

  return (
    <div data-idle>
      <Checklist done={state.done} onPick={goTo} />

      <div className="mt-3 mb-5 flex flex-col gap-x-6 gap-y-1 border-t pt-4 text-[0.9375rem] lg:mb-5 lg:flex-row lg:items-center lg:justify-between">
        <p className="text-text-2">
          This is a demo. Nothing you do here is sent or saved.{' '}
          <button
            type="button"
            onClick={startOver}
            className="-my-2.5 py-2.5 font-medium text-text underline decoration-line-strong underline-offset-4 transition-colors duration-150 hover:decoration-text"
          >
            Start over
          </button>
        </p>
        <div className="flex min-h-6 flex-wrap items-center gap-x-4 gap-y-2">
          <p role="status">
            {finished ? 'All four done. That is how you run a show.' : state.news}
          </p>
          {finished && (
            <ButtonLink href="#install" variant="secondary" className="lg:-my-2">
              Set up your own
            </ButtonLink>
          )}
        </div>
      </div>

      <Software
        phase={state.phase}
        cue={cue}
        onCut={cut}
        onToggle={toggleSoftware}
        cutButton={cutButton}
        streamButton={streamButton}
      />

      <div
        role="group"
        aria-label="Side to show"
        className="mb-3 grid grid-cols-2 rounded-full bg-surface p-1 shadow-[inset_0_0_0_1px_var(--color-line)] lg:hidden forced-colors:border"
      >
        {sides.map(({ id, label }) => (
          <button
            key={id}
            type="button"
            aria-pressed={side === id}
            onClick={() => setSide(id)}
            className={cn(
              'relative h-11 rounded-full text-[0.9375rem] font-medium transition-colors duration-150',
              side === id ? 'text-text' : 'text-text-2 hover:text-text',
            )}
          >
            {side === id && (
              <motion.span
                layoutId="control-side"
                transition={{ duration: 0.24, ease: [0.22, 1, 0.36, 1] }}
                className="absolute inset-0 rounded-full bg-raised shadow-[inset_0_0_0_1px_var(--color-line-strong)] forced-colors:border-2 forced-colors:border-[Highlight]"
              />
            )}
            <span className="relative">{label}</span>
          </button>
        ))}
      </div>

      <div className="grid gap-5 lg:h-[43rem] min-[1800px]:-mx-24 lg:grid-cols-[minmax(0,1.32fr)_minmax(0,1fr)]">
        <div
          role="group"
          aria-label="Viewer page"
          className={cn('flex min-h-0 min-w-0 flex-col', side !== 'viewer' && 'max-lg:hidden')}
        >
          <Caption title="The page your viewers open" address="stream.example.com" />
          <Viewer state={state} shown={side === 'viewer'} onSend={send} input={chatInput} />
        </div>

        <div
          role="group"
          aria-label="Admin"
          className={cn('flex min-h-0 min-w-0 flex-col', side !== 'admin' && 'max-lg:hidden')}
        >
          <Caption title="Your admin" address="stream.example.com/admin" />
          <Admin
            state={state}
            cue={cue}
            list={messageList}
            endButton={endButton}
            againButton={againButton}
            onRename={title => dispatch({ type: 'renamed', title })}
            onVisibility={(id, hidden) => dispatch({ type: 'visibility', id, hidden })}
            onEnd={end}
            onAllow={allow}
          />
        </div>
      </div>
    </div>
  );
};
