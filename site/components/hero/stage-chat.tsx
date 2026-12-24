'use client';

import { SentIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import { useLive } from '@/components/live/live-provider';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';

type Message = { id: number; text: string };

export const StageChat = () => {
  const { status, startedAt } = useLive();
  const live = status === 'live';
  const [messages, setMessages] = useState<Message[]>([]);
  const [draft, setDraft] = useState('');
  const list = useRef<HTMLDivElement>(null);
  const next = useRef(0);

  // Every show starts with an empty chat.
  useEffect(() => {
    setMessages([]);
    setDraft('');
  }, [startedAt]);

  useEffect(() => {
    list.current?.scrollTo({ top: list.current.scrollHeight });
  }, [messages]);

  const send = (event: FormEvent) => {
    event.preventDefault();
    const text = draft.trim();
    if (!text || !live) return;
    next.current += 1;
    setMessages(old => [...old.slice(-30), { id: next.current, text }]);
    setDraft('');
  };

  return (
    <div className="flex h-60 min-h-0 flex-col border-t lg:h-auto lg:border-t-0 lg:border-l">
      <p className="border-b px-4 py-2.5 text-[0.9375rem] font-semibold max-lg:hidden">Chat</p>
      <div
        ref={list}
        role="log"
        aria-label="Chat"
        tabIndex={0}
        className="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto overscroll-contain px-2 py-3"
      >
        <p className="mt-auto px-2 text-[0.8125rem] text-text-3">
          {live ? 'You joined the chat. Say something.' : 'Chat opens when the stream starts.'}
        </p>
        <AnimatePresence initial={false}>
          {messages.map(message => (
            <motion.p
              key={message.id}
              initial={{ opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.18, ease: [0.22, 1, 0.36, 1] }}
              className="rounded-lg px-2 py-1 text-[0.9375rem] leading-snug wrap-anywhere"
            >
              <span className="block text-sm font-semibold text-user-1">You</span>
              {message.text}
            </motion.p>
          ))}
        </AnimatePresence>
      </div>
      <form onSubmit={send} className="p-2.5">
        <div
          className={cn(
            'flex items-center rounded-full bg-raised pr-1 pl-4 shadow-[inset_0_0_0_1px_var(--color-line)] transition-opacity duration-200 focus-within:shadow-[inset_0_0_0_1px_var(--color-line-strong)]',
            !live && 'opacity-60',
          )}
        >
          <input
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
            className="grid size-10 place-items-center rounded-full text-text-2 transition-[color,background-color,transform] duration-150 enabled:hover:bg-wash enabled:hover:text-text enabled:active:scale-95 disabled:opacity-50"
          >
            <Icon icon={SentIcon} />
          </button>
        </div>
      </form>
    </div>
  );
};
