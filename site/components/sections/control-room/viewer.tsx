import { PauseIcon, PlayIcon, Sent02Icon, ViewIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion, useInView } from 'motion/react';
import { useLayoutEffect, useRef, useState, type FormEvent, type RefObject } from 'react';
import { Uptime } from '@/components/live/uptime';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { cn } from '@/lib/cn';
import { asset } from '@/lib/site';
import { Picture } from './picture';
import { isOnAir, MESSAGE_LIMIT, SERVER, YOU, type Entry, type State } from './state';

const ease = [0.22, 1, 0.36, 1] as const;

const Line = ({ entry }: { entry: Entry }) =>
  entry.kind === 'action' ? (
    <p className="flex items-center gap-3 px-2 py-1.5 text-center text-[0.8125rem] leading-5 text-text-2 before:h-px before:min-w-3 before:flex-1 before:bg-line after:h-px after:min-w-3 after:flex-1 after:bg-line">
      <span className="min-w-0 wrap-anywhere">
        {entry.text}
        {entry.strong && (
          <>
            {' '}
            <strong className="font-semibold text-text">{entry.strong}</strong>
          </>
        )}
      </span>
    </p>
  ) : (
    <div
      className={cn(
        'rounded-chip px-2 py-1 text-[0.9375rem] leading-[1.45]',
        entry.own && 'bg-user-3/9',
      )}
    >
      <p className="text-sm font-semibold" style={{ color: entry.color }}>
        {entry.author}
        {entry.own && <span className="font-normal text-text-3"> (you)</span>}
      </p>
      <p dir="auto" className="wrap-anywhere">
        {entry.text}
      </p>
    </div>
  );

type ChatProps = {
  live: boolean;
  entries: Entry[];
  // The chat cannot be scrolled while it is not on screen.
  shown: boolean;
  onSend: (text: string) => void;
  input: RefObject<HTMLInputElement | null>;
};

const Chat = ({ live, entries, shown, onSend, input }: ChatProps) => {
  const [draft, setDraft] = useState('');
  const log = useRef<HTMLDivElement>(null);
  // Follows the conversation until the visitor scrolls back in it.
  const following = useRef(true);
  const visible = entries.filter(entry => entry.kind === 'action' || !entry.hidden);

  // Before the next frame, or a late scroll event could count as scrolling back.
  useLayoutEffect(() => {
    if (following.current) log.current?.scrollTo({ top: log.current.scrollHeight });
  }, [entries, shown]);

  const send = (event: FormEvent) => {
    event.preventDefault();
    const text = draft.trim();
    if (!live || !text) return;
    following.current = true;
    onSend(text);
    setDraft('');
    input.current?.focus();
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col border-t">
      <div
        ref={log}
        role="group"
        aria-label="Chat messages"
        tabIndex={0}
        onScroll={({ currentTarget: box }) => {
          if (box.clientHeight)
            following.current = box.scrollHeight - box.scrollTop - box.clientHeight < 40;
        }}
        className="flex h-60 flex-col overflow-y-auto overscroll-contain px-2 pt-3 pb-1 -outline-offset-2 lg:h-0 lg:flex-1"
      >
        <ul className="mt-auto space-y-1">
          <AnimatePresence initial={false}>
            {visible.map(entry => (
              <motion.li
                key={entry.id}
                initial={{ opacity: 0, y: 8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, transition: { duration: 0.12 } }}
                transition={{ duration: 0.18, ease }}
              >
                <Line entry={entry} />
              </motion.li>
            ))}
          </AnimatePresence>
        </ul>
      </div>
      <form onSubmit={send} className="p-2.5">
        <div
          className={cn(
            'flex items-center rounded-full bg-raised pr-1 pl-4 shadow-[inset_0_0_0_1px_var(--color-line-strong)]',
            'has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-text',
            !live && 'shadow-[inset_0_0_0_1px_var(--color-line)]',
          )}
        >
          <input
            ref={input}
            value={draft}
            onChange={event => setDraft(event.target.value)}
            disabled={!live}
            maxLength={MESSAGE_LIMIT}
            aria-label="Send a message"
            placeholder={live ? 'Send a message' : 'Chat is offline'}
            autoComplete="off"
            enterKeyHint="send"
            className="h-11 min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-text-3 md:text-[0.9375rem]"
          />
          <button
            type="submit"
            disabled={!live || !draft.trim()}
            aria-label="Send"
            className="grid size-11 shrink-0 place-items-center rounded-full text-text transition-[background-color,color,transform] duration-150 enabled:hover:bg-wash enabled:active:scale-95 disabled:text-text-3 md:size-9"
          >
            <Icon icon={Sent02Icon} />
          </button>
        </div>
      </form>
    </div>
  );
};

// Covers the last picture while the server waits for the software to return.
const Reconnecting = () => (
  <motion.div
    initial={{ opacity: 0 }}
    animate={{ opacity: 1 }}
    exit={{ opacity: 0 }}
    transition={{ duration: 0.28 }}
    className="absolute inset-0 grid place-items-center bg-black/45 p-3"
  >
    <div className="flex max-w-[26rem] items-center gap-3.5 rounded-control bg-[rgb(14_13_12/88%)] py-3 pr-4.5 pl-3.5">
      <span
        aria-hidden="true"
        className="size-5 shrink-0 animate-spin rounded-full border-2 border-white/25 border-t-white"
      />
      <div className="leading-[1.35]">
        <p className="text-[0.9375rem] font-semibold">Reconnecting</p>
        <p className="text-[0.8125rem] text-white/78">
          The stream lost its connection. When it is back, it goes on here by itself.
        </p>
      </div>
    </div>
  </motion.div>
);

type Props = {
  state: State;
  shown: boolean;
  onSend: (text: string) => void;
  input: RefObject<HTMLInputElement | null>;
};

export const Viewer = ({ state, shown, onSend, input }: Props) => {
  const { dry, startedAt, title, entries, audience, round } = state;
  const live = isOnAir(state);
  const [paused, setPaused] = useState(false);
  const picture = useRef<HTMLDivElement>(null);
  const inView = useInView(picture);

  return (
    <div className="panel relative flex min-h-0 flex-1 flex-col overflow-hidden">
      <span
        aria-hidden="true"
        className={cn(
          'absolute inset-x-[18%] top-0 z-10 h-[1.5px] bg-linear-to-r from-transparent via-live to-transparent transition-opacity duration-500',
          !live && 'opacity-0',
        )}
      />
      <div className="flex items-center gap-2.5 px-3.5 py-2.5">
        <img src={asset('/img/mark.png')} alt="" width={32} height={25} loading="lazy" />
        <p className="min-w-0 flex-1 truncate text-[0.9375rem] font-semibold">{SERVER}</p>
        <p className="flex min-w-0 items-center gap-2 text-[0.8125rem] text-text-2">
          <span
            aria-hidden="true"
            className="grid size-6 shrink-0 place-items-center rounded-full bg-user-3/16 text-xs font-semibold text-user-3"
          >
            z
          </span>
          <span className="truncate max-[23rem]:sr-only">{YOU}</span>
        </p>
      </div>

      <div className="px-2">
        <div
          ref={picture}
          className="relative aspect-video overflow-hidden rounded-control bg-[#14120f] outline-1 -outline-offset-1 outline-white/10"
        >
          <AnimatePresence initial={false}>
            {live ? (
              <motion.div
                key="picture"
                role="img"
                aria-label="Drawing of a record playing on a turntable, seen from above"
                className="absolute inset-0"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.28 }}
              >
                <Picture playing={inView && !paused && !dry} />
              </motion.div>
            ) : (
              <motion.div
                key="offline"
                className="absolute inset-0 grid place-content-center justify-items-center gap-1 p-4 text-center"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                exit={{ opacity: 0 }}
                transition={{ duration: 0.28 }}
              >
                <span
                  aria-hidden="true"
                  className="dots absolute inset-0 [mask-image:radial-gradient(ellipse_60%_80%_at_50%_0,#000,transparent)]"
                />
                <p className="relative text-lg font-semibold sm:text-xl">{SERVER}</p>
                <p className="relative text-[0.9375rem] text-text-2">
                  This stream is offline. Check back soon!
                </p>
              </motion.div>
            )}
          </AnimatePresence>
          <AnimatePresence>{dry && <Reconnecting />}</AnimatePresence>
          {live && !dry && (
            <button
              type="button"
              onClick={() => setPaused(!paused)}
              aria-label={paused ? 'Play the picture' : 'Pause the picture'}
              className="absolute bottom-2 left-2 grid size-11 place-items-center rounded-full bg-[rgb(16_15_13/78%)] text-text transition-[background-color,transform] duration-150 hover:bg-bg active:scale-95 motion-reduce:hidden md:size-9"
            >
              <Icon icon={paused ? PlayIcon : PauseIcon} size={16} />
            </button>
          )}
        </div>
      </div>

      <div className="px-4 pt-3 pb-4">
        <p className="line-clamp-2 text-xl leading-tight font-semibold tracking-[-0.02em] wrap-anywhere">
          {title}
        </p>
        <div className="mt-2 flex h-[1.625rem] items-center gap-3 text-text-2">
          <LiveBadge live={live} />
          {live && (
            <>
              {startedAt ? (
                <Uptime since={startedAt} />
              ) : (
                <span className="font-mono text-[0.8125rem]">0:00</span>
              )}
              <span className="flex items-center gap-1.5 text-[0.8125rem] tabular-nums">
                <Icon icon={ViewIcon} size={16} />
                {audience.at(-1)}
                <span className="sr-only">watching</span>
              </span>
            </>
          )}
        </div>
      </div>

      <Chat key={round} live={live} entries={entries} shown={shown} onSend={onSend} input={input} />
    </div>
  );
};
