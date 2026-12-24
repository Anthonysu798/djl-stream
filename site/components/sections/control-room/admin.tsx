import {
  Alert02Icon,
  StopCircleIcon,
  ViewIcon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type KeyboardEvent,
  type RefObject,
} from 'react';
import { flushSync } from 'react-dom';
import { Uptime } from '@/components/live/uptime';
import { Button } from '@/components/ui/button';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { cn } from '@/lib/cn';
import { isOnAir, TITLE_LIMIT, type Message, type Phase, type State, type Step } from './state';

// Shows where a step of the checklist is done, also to people using a mouse.
export const cueRing = 'outline-2 outline-offset-3 outline-text';

type TitleProps = {
  title: string;
  onRename: (title: string) => void;
};

const TitleField = ({ title, onRename }: TitleProps) => {
  const input = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState(title);
  const next = draft.trim();
  const changed = draft !== title;
  const left = TITLE_LIMIT - draft.length;

  const save = (event: FormEvent) => {
    event.preventDefault();
    // Save and Cancel go away, so the field takes the focus back.
    input.current?.focus();
    if (!next) return;
    setDraft(next);
    if (next !== title) onRename(next);
  };
  const cancel = () => {
    setDraft(title);
    input.current?.focus();
  };

  return (
    <form onSubmit={save} className="px-4 pt-3.5 pb-4">
      <div className="mb-1.5 flex justify-between gap-3 text-[0.8125rem] text-text-2">
        <label htmlFor="control-title-field">Stream title</label>
        {changed && left <= 20 && <span className="tabular-nums">{left} characters left</span>}
      </div>
      <div className="flex items-center rounded-control bg-raised shadow-[inset_0_0_0_1px_var(--color-line-strong)] has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-text">
        <input
          ref={input}
          id="control-title-field"
          value={draft}
          onChange={event => setDraft(event.target.value)}
          onKeyDown={event => event.key === 'Escape' && setDraft(title)}
          maxLength={TITLE_LIMIT}
          autoComplete="off"
          enterKeyHint="done"
          className="h-11 min-w-0 flex-1 bg-transparent px-3.5 text-base outline-none md:text-[0.9375rem]"
        />
        {changed && (
          <span className="flex shrink-0 gap-1 pr-1 text-sm font-medium">
            <button
              type="button"
              onClick={cancel}
              className="h-11 rounded-chip px-2.5 md:h-9 text-text-2 transition-colors duration-150 hover:bg-wash hover:text-text"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={!next}
              className="h-11 rounded-chip bg-text px-3 md:h-9 text-bg transition-[background-color,transform] duration-150 enabled:hover:bg-white enabled:active:scale-[0.97] disabled:opacity-50"
            >
              Save
            </button>
          </span>
        )}
      </div>
    </form>
  );
};

const Rolling = ({ value }: { value: string }) => (
  <span className="relative inline-grid overflow-hidden tabular-nums">
    <AnimatePresence initial={false} mode="popLayout">
      <motion.span
        key={value}
        initial={{ y: '70%', opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        exit={{ y: '-70%', opacity: 0 }}
        transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
      >
        {value}
      </motion.span>
    </AnimatePresence>
  </span>
);

const Audience = ({ values }: { values: number[] }) => {
  const recent = values.slice(-6);
  const top = Math.max(...recent, 1);
  const across = 96 / Math.max(1, recent.length - 1);
  const points = recent.map((value, index) => `${index * across},${26 - (value / top) * 22}`);
  return (
    <svg viewBox="0 0 96 28" width="96" height="28" aria-hidden="true" className="mt-2">
      {recent.length > 1 ? (
        <>
          <polygon points={`0,28 ${points.join(' ')} 96,28`} className="fill-live/14" />
          <polyline
            points={points.join(' ')}
            fill="none"
            strokeWidth="1.5"
            strokeLinejoin="round"
            className="stroke-live"
          />
        </>
      ) : (
        <path d="M0 26.5h96" className="stroke-line-strong" />
      )}
    </svg>
  );
};

const WAIT = 20;

// The server says how much time is left, and the admin counts on.
const useCountdown = (counting: boolean) => {
  const [left, setLeft] = useState(WAIT);
  useEffect(() => {
    if (!counting) return undefined;
    const timer = setInterval(() => setLeft(now => Math.max(1, now - 1)), 1000);
    return () => {
      clearInterval(timer);
      setLeft(WAIT);
    };
  }, [counting]);
  return left;
};

type HealthProps = { phase: Phase; live: boolean; measured: boolean };

// The words are those of the admin. It keeps the last score while a connection
// is lost, in the color of a warning.
const Health = ({ phase, live, measured }: HealthProps) => {
  const known = live && measured;
  const left = useCountdown(phase === 'lost');
  const warns = phase === 'lost' || phase === 'back';
  const verdict = () => {
    if (phase === 'lost') {
      return [
        'Waiting for your software',
        `The connection was lost. The stream goes on if your software is back within ${left} seconds. Viewers see that it is reconnecting.`,
      ];
    }
    if (phase === 'back') {
      return [
        'Reconnecting',
        'Your software is back. Viewers see the picture again within seconds.',
      ];
    }
    if (known) return ['Everything looks good', '100% of players are playing without errors.'];
    return live
      ? ['Waiting for viewers', "Health is measured by your viewers' players."]
      : ['Off air', 'Health is measured while you are live.'];
  };
  const [title, reason] = verdict();
  return (
    <>
      <dd className="mt-0.5 text-2xl leading-8 font-semibold tracking-[-0.02em]">
        <Rolling value={known ? '100%' : 'None yet'} />
      </dd>
      <dd aria-hidden="true" className="mt-2 flex h-4 gap-[3px]">
        {Array.from({ length: 20 }, (_, index) => (
          <span
            key={index}
            style={{ transitionDelay: known ? `${index * 12}ms` : '0ms' }}
            className={cn(
              'min-w-0 flex-1 rounded-[2px] transition-colors duration-200',
              !known && 'bg-white/10',
              known && (warns ? 'bg-warning' : 'bg-ok'),
            )}
          />
        ))}
      </dd>
      <dd className="mt-2.5 text-[0.8125rem] leading-5 text-text-2">
        <span className="font-medium text-text">{title}.</span> {reason}
      </dd>
    </>
  );
};

type ConfirmProps = { onCancel: () => void; onEnd: () => void };

// The question the admin asks, in its own words.
const Confirm = ({ onCancel, onEnd }: ConfirmProps) => {
  const box = useRef<HTMLDivElement>(null);
  const end = useRef<HTMLButtonElement>(null);
  useEffect(() => end.current?.focus({ preventScroll: true }), []);

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.key === 'Escape') onCancel();
    if (event.key !== 'Tab') return;
    // Two buttons, so either way leads to the other one.
    event.preventDefault();
    const buttons = [...(box.current?.querySelectorAll('button') ?? [])];
    buttons.find(button => button !== document.activeElement)?.focus();
  };

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={{ duration: 0.16 }}
      onClick={event => event.target === event.currentTarget && onCancel()}
      className="absolute inset-0 z-10 grid content-start justify-items-center bg-[rgb(8_7_6/72%)] p-4 pt-16"
    >
      <div
        ref={box}
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="control-end-title"
        aria-describedby="control-end-text"
        onKeyDown={onKeyDown}
        className="max-w-md rounded-control bg-raised p-5 shadow-[inset_0_0_0_1px_var(--color-line-strong),var(--shadow-panel)]"
      >
        <p id="control-end-title" className="text-lg font-semibold">
          End the stream?
        </p>
        <p id="control-end-text" className="mt-1.5 text-[0.9375rem] leading-normal text-text-2">
          Viewers see the end right away. Your broadcasting software is not told. What it goes on
          sending is not shown or stored, and it cannot bring the stream back by reconnecting.
        </p>
        <div className="mt-5 flex flex-wrap justify-end gap-2">
          <Button variant="quiet" onClick={onCancel} className="px-4">
            Keep streaming
          </Button>
          <Button ref={end} onClick={onEnd}>
            End stream
          </Button>
        </div>
      </div>
    </motion.div>
  );
};

type NoticeProps = {
  state: State;
  cue: Step | null;
  again: RefObject<HTMLButtonElement | null>;
  onAllow: () => void;
};

// What the admin shows at the top of its pages when something needs attention.
const Notice = ({ state: { phase }, cue, again, onAllow }: NoticeProps) => (
  <AnimatePresence initial={false}>
    {(phase === 'ended' || phase === 'returning') && (
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        exit={{ opacity: 0, transition: { duration: 0 } }}
        transition={{ duration: 0.2 }}
        className="flex flex-wrap items-start gap-x-3 gap-y-2.5 border-b px-4 py-3"
      >
        <Icon icon={Alert02Icon} size={18} className="mt-0.5 shrink-0 text-warning" />
        <div className="min-w-0 flex-1 basis-56 text-sm leading-5">
          <p className="font-semibold">Your software is still sending</p>
          <p className="mt-0.5 text-text-2">
            You ended this stream, so nobody sees it. Stop it in your software too, or go live
            again.
          </p>
        </div>
        <Button
          ref={again}
          variant="secondary"
          aria-disabled={phase === 'returning'}
          onClick={() => phase === 'ended' && onAllow()}
          className={cn('px-4', cue === 'restart' && cueRing)}
        >
          Go live again
        </Button>
      </motion.div>
    )}
  </AnimatePresence>
);

type RowProps = { message: Message; cued: boolean; onToggle: () => void };

const Row = ({ message, cued, onToggle }: RowProps) => (
  <li className="flex items-center gap-3 px-4 py-2.5">
    <span
      aria-hidden="true"
      style={{
        color: message.color,
        background: `color-mix(in oklab, ${message.color} 18%, transparent)`,
      }}
      className="grid size-7 shrink-0 place-items-center self-start rounded-full text-xs font-semibold uppercase"
    >
      {message.author[0]}
    </span>
    <div className="min-w-0 flex-1 text-sm leading-5">
      <p className="flex items-center gap-2 font-medium">
        <span className="truncate">{message.author}</span>
        {message.hidden && (
          <span className="rounded-md bg-raised px-1.5 text-xs font-normal text-text-2">
            Hidden
          </span>
        )}
      </p>
      <p
        dir="auto"
        className={cn(
          'line-clamp-2 wrap-anywhere transition-colors duration-150',
          message.hidden ? 'text-text-3' : 'text-text-2',
        )}
      >
        {message.text}
      </p>
    </div>
    <button
      type="button"
      data-hide={!message.hidden || undefined}
      onClick={onToggle}
      aria-label={`${message.hidden ? 'Show' : 'Hide'} message from ${message.author}: ${message.text}`}
      className={cn(
        'flex h-11 w-[4.75rem] shrink-0 items-center justify-center gap-1.5 rounded-full text-sm font-medium text-text-2 transition-[background-color,color,transform] duration-150 hover:bg-wash hover:text-text active:scale-[0.97] md:h-9',
        cued && cueRing,
      )}
    >
      <Icon icon={message.hidden ? ViewIcon : ViewOffSlashIcon} size={16} />
      {message.hidden ? 'Show' : 'Hide'}
    </button>
  </li>
);

type Props = {
  state: State;
  cue: Step | null;
  onRename: (title: string) => void;
  onVisibility: (id: string, hidden: boolean) => void;
  onEnd: () => void;
  onAllow: () => void;
  list: RefObject<HTMLDivElement | null>;
  endButton: RefObject<HTMLButtonElement | null>;
  againButton: RefObject<HTMLButtonElement | null>;
};

export const Admin = ({
  state,
  cue,
  onRename,
  onVisibility,
  onEnd,
  onAllow,
  list,
  endButton,
  againButton,
}: Props) => {
  const { phase, startedAt, measured, title, entries, audience, round } = state;
  const live = isOnAir(state);
  // Which stream the question is about, so that it is gone for good with it.
  const [askedAbout, setAskedAbout] = useState<number | null>(null);
  const asking = live && askedAbout !== null && askedAbout === startedAt;
  const messages = entries.filter(entry => entry.kind === 'message').reverse();
  const hidden = messages.filter(message => message.hidden).length;
  // The step points at the message that most obviously has to go.
  const target =
    messages.find(message => message.author === 'win-big-now' && !message.hidden) ??
    messages.find(message => !message.hidden);

  const keep = () => {
    flushSync(() => setAskedAbout(null));
    endButton.current?.focus({ preventScroll: true });
  };

  return (
    <div className="panel relative flex min-h-0 flex-1 flex-col overflow-hidden">
      <AnimatePresence>
        {asking && (
          <Confirm
            onCancel={keep}
            onEnd={() => {
              setAskedAbout(null);
              onEnd();
            }}
          />
        )}
      </AnimatePresence>
      <div inert={asking} className="flex min-h-0 flex-1 flex-col">
        <div className="flex h-14 shrink-0 items-center gap-3 border-b pr-2 pl-4 text-text-2">
          <LiveBadge live={live} />
          {live && startedAt && <Uptime since={startedAt} />}
          {(phase === 'lost' || phase === 'back') && (
            <span className="truncate text-[0.8125rem] max-sm:hidden">Reconnecting</span>
          )}
          {live && (
            <Button
              ref={endButton}
              variant="secondary"
              onClick={() => setAskedAbout(startedAt)}
              className={cn('ml-auto px-4 text-sm md:h-9', cue === 'restart' && cueRing)}
            >
              <Icon icon={StopCircleIcon} size={16} />
              End stream
            </Button>
          )}
        </div>
        <Notice state={state} cue={cue} again={againButton} onAllow={onAllow} />
        <TitleField key={round} title={title} onRename={onRename} />
        <dl className="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)] border-y">
          <div className="border-r px-4 py-3.5">
            <dt className="text-[0.8125rem] text-text-2">Watching now</dt>
            <dd className="mt-0.5 text-2xl leading-8 font-semibold tracking-[-0.02em]">
              <Rolling value={String(audience.at(-1) ?? 0)} />
            </dd>
            <dd>
              <Audience values={audience} />
            </dd>
          </div>
          <div className="px-4 py-3.5">
            <dt className="text-[0.8125rem] text-text-2">Players without errors</dt>
            <Health phase={phase} live={live} measured={measured} />
          </div>
        </dl>
        <div className="flex items-baseline justify-between gap-3 px-4 pt-3.5 pb-1.5">
          <h4 className="font-semibold">Messages</h4>
          <p className="text-[0.8125rem] text-text-2 tabular-nums">
            {messages.length - hidden} visible, {hidden} hidden
          </p>
        </div>
        <div
          ref={list}
          role="group"
          aria-label="Messages in the admin"
          tabIndex={0}
          className="max-h-80 overflow-y-auto overscroll-contain pb-1.5 -outline-offset-2 lg:h-0 lg:max-h-none lg:flex-1"
        >
          <ul className="divide-y divide-line">
            {messages.map(message => (
              <Row
                key={message.id}
                message={message}
                cued={cue === 'hide' && message === target}
                onToggle={() => onVisibility(message.id, !message.hidden)}
              />
            ))}
          </ul>
        </div>
      </div>
    </div>
  );
};
