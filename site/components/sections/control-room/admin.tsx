import { ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { useState, type FormEvent, type RefObject } from 'react';
import { Uptime } from '@/components/live/uptime';
import { Icon } from '@/components/ui/icon';
import { LiveBadge } from '@/components/ui/live-badge';
import { cn } from '@/lib/cn';
import { TITLE_LIMIT, type Message, type State } from './state';

// Shows where a step of the checklist is done, also to people using a mouse.
export const cueRing = 'outline-2 outline-offset-3 outline-text';

type TitleProps = {
  title: string;
  onRename: (title: string) => void;
  input: RefObject<HTMLInputElement | null>;
};

const TitleField = ({ title, onRename, input }: TitleProps) => {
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

const Health = ({ live, measured }: { live: boolean; measured: boolean }) => {
  const known = live && measured;
  const [title, reason] = known
    ? ['Everything looks good', '100% of players are playing without errors.']
    : live
      ? ['Waiting for viewers', "Health is measured by your viewers' players."]
      : ['Off air', 'Health is measured while you are live.'];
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
              known ? 'bg-ok' : 'bg-white/10',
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
  cued: boolean;
  onRename: (title: string) => void;
  onVisibility: (id: string, hidden: boolean) => void;
  titleInput: RefObject<HTMLInputElement | null>;
  list: RefObject<HTMLDivElement | null>;
};

export const Admin = ({ state, cued, onRename, onVisibility, titleInput, list }: Props) => {
  const { live, startedAt, measured, title, entries, audience, round } = state;
  const messages = entries.filter(entry => entry.kind === 'message').reverse();
  const hidden = messages.filter(message => message.hidden).length;
  // The step points at the message that most obviously has to go.
  const target =
    messages.find(message => message.author === 'win-big-now' && !message.hidden) ??
    messages.find(message => !message.hidden);

  return (
    <div className="panel flex min-h-0 flex-1 flex-col overflow-hidden">
      <div className="flex h-12 shrink-0 items-center gap-3 border-b px-4 text-text-2">
        <LiveBadge live={live} />
        {live && startedAt && <Uptime since={startedAt} />}
        <span className="ml-auto text-[0.8125rem]">Admin</span>
      </div>
      <TitleField key={round} title={title} onRename={onRename} input={titleInput} />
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
          <Health live={live} measured={measured} />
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
              cued={cued && message === target}
              onToggle={() => onVisibility(message.id, !message.hidden)}
            />
          ))}
        </ul>
      </div>
    </div>
  );
};
