'use client';

import { SentIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion, useInView, useReducedMotion } from 'motion/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { useLive } from '@/components/live/live-provider';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';

type Message = { id: number; name: string; color: string; text: string };

const you = { name: 'You', color: 'text-user-1' };

// What people say during the sample show.
const sample: Message[] = [
  { name: 'Marlow', color: 'text-user-5', text: 'evening all' },
  { name: 'ines k', color: 'text-user-2', text: 'made it in time for side B' },
  { name: 'tapehead', color: 'text-user-3', text: 'what pressing is it?' },
  { name: 'Ruth Adeyemi', color: 'text-user-4', text: 'the green label one, I think' },
  { name: 'Marlow', color: 'text-user-5', text: 'turning the lights off for this one' },
].map((message, index) => ({ ...message, id: -1 - index }));

// Two are there from the start and the others arrive one by one, once.
const useSampleChat = (running: boolean) => {
  const still = useReducedMotion();
  const [count, setCount] = useState(2);
  useEffect(() => {
    if (!running || count >= sample.length) return undefined;
    if (still) {
      setCount(sample.length);
      return undefined;
    }
    const timer = setTimeout(() => setCount(count + 1), 1900);
    return () => clearTimeout(timer);
  }, [running, count, still]);
  return sample.slice(0, count);
};

export const StageChat = () => {
  const { status, startedAt } = useLive();
  const live = status === 'live';
  const [messages, setMessages] = useState<Message[]>([]);
  const [draft, setDraft] = useState('');
  const list = useRef<HTMLDivElement>(null);
  const input = useRef<HTMLInputElement>(null);
  const next = useRef(0);
  const sampling = status === 'offline' || status === 'asking';
  const said = useSampleChat(useInView(list) && sampling);
  // Going live again, the visitor's own chat stays until the new one starts.
  const shown = sampling && !messages.length ? said : messages;

  // Every show starts with an empty chat. What was said stays until then.
  useEffect(() => {
    if (!startedAt) return;
    setMessages([]);
    setDraft('');
  }, [startedAt]);

  useEffect(() => {
    list.current?.scrollTo({ top: list.current.scrollHeight });
  }, [shown.length]);

  const send = (event: FormEvent) => {
    event.preventDefault();
    const text = draft.trim();
    if (!text || !live) return;
    next.current += 1;
    setMessages(old => [...old.slice(-30), { ...you, id: next.current, text }]);
    setDraft('');
    // The button is out of use again until something is written.
    input.current?.focus();
  };

  return (
    <div className="flex h-60 min-h-0 flex-col border-t lg:h-auto lg:border-t-0 lg:border-l">
      <p className="border-b px-4 py-2.5 text-[0.9375rem] font-semibold max-lg:hidden">Chat</p>
      <div
        ref={list}
        role={live ? 'log' : 'group'}
        aria-label="Chat"
        tabIndex={0}
        className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto overscroll-contain px-2 py-3"
      >
        <p className="mt-auto px-2 text-[0.8125rem] text-text-3">
          {live && 'You joined the chat. Say something.'}
          {sampling && !messages.length && 'A sample chat. Go live to write in it.'}
          {status === 'ended' && 'The chat has ended.'}
        </p>
        <AnimatePresence initial={false}>
          {shown.map(message => (
            <motion.p
              key={message.id}
              initial={{ opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.18, ease: [0.22, 1, 0.36, 1] }}
              className="rounded-lg px-2 py-1 text-[0.9375rem] leading-snug wrap-anywhere"
            >
              <span className={cn('block text-sm font-semibold', message.color)}>
                {message.name}
              </span>
              {message.text}
            </motion.p>
          ))}
        </AnimatePresence>
      </div>
      <form onSubmit={send} className="p-2.5">
        <div
          className={cn(
            'flex items-center rounded-full bg-raised pr-1 pl-4 shadow-[inset_0_0_0_1px_var(--color-line)] transition-opacity duration-200 has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-text',
            !live && 'opacity-60',
          )}
        >
          <input
            ref={input}
            value={draft}
            onChange={event => setDraft(event.target.value)}
            disabled={!live}
            maxLength={200}
            aria-label="Send a message"
            placeholder="Send a message"
            className="h-11 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-text-3 md:text-[0.9375rem]"
          />
          <button
            type="submit"
            disabled={!live || !draft.trim()}
            aria-label="Send"
            className="grid size-11 place-items-center rounded-full text-text-2 md:size-10 transition-[color,background-color,transform] duration-150 enabled:hover:bg-wash enabled:hover:text-text enabled:active:scale-95 disabled:opacity-50"
          >
            <Icon icon={SentIcon} />
          </button>
        </div>
      </form>
    </div>
  );
};
