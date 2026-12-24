'use client';

import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { AnimatePresence, motion } from 'motion/react';
import { useId, useRef, useState, type FormEvent } from 'react';
import { Icon } from '@/components/ui/icon';
import { cn } from '@/lib/cn';
import { blocks, isSame, MAX_LENGTH, refusal as refusalOf, tidy } from './blocked-words';
import { Switch } from './controls';

type Person = {
  name: string;
  color: string;
  about: string;
  text: string;
  minutes: number;
  moderator?: boolean;
};

const people: Person[] = [
  {
    name: 'Marlow',
    color: 'text-user-5',
    about: 'Moderator',
    text: 'evening all, the set starts in a minute',
    minutes: 90_000,
    moderator: true,
  },
  {
    name: 'ines k',
    color: 'text-user-2',
    about: 'Here since March',
    text: 'that one again, that one again, that one again',
    minutes: 90_000,
  },
  {
    name: 'quiet-harbor',
    color: 'text-user-4',
    about: 'First visit, 6 minutes ago',
    text: 'found this by accident, staying for the next one',
    minutes: 6,
  },
  {
    name: 'win-big-now',
    color: 'text-user-1',
    about: 'First visit, 1 minute ago',
    text: 'free pr1zes, click the link on my page',
    minutes: 1,
  },
];

// What the server answers, in its own words.
const answers = {
  blocked: 'Your message was not sent because it has a word that is not allowed in this chat.',
  tooNew:
    'You have not been an established chat participant long enough to take part in chat. Please enjoy the stream and try again later.',
  timedOut: 'You are timed out. You can write again in 10 minutes.',
};

type Reason = keyof typeof answers;
const order: Reason[] = ['blocked', 'tooNew', 'timedOut'];

const Words = ({ words, onChange }: { words: string[]; onChange: (words: string[]) => void }) => {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const [draft, setDraft] = useState('');
  const [problem, setProblem] = useState('');

  const add = (event: FormEvent) => {
    event.preventDefault();
    const word = tidy(draft);
    if (!word) return;
    const said = refusalOf(word);
    setProblem(said);
    if (said) return;
    if (!words.some(other => isSame(other, word))) onChange([...words, word]);
    setDraft('');
  };

  return (
    <form data-idle onSubmit={add} className="min-w-0">
      <label htmlFor={id} className="text-[0.9375rem] font-medium">
        Blocked words
      </label>
      <div className="mt-1.5 flex min-h-11 flex-wrap items-center gap-1 rounded-control bg-bg p-1 shadow-[inset_0_0_0_1px_var(--color-line-strong)] has-[input:focus-visible]:outline-2 has-[input:focus-visible]:outline-offset-2 has-[input:focus-visible]:outline-text">
        {words.map(word => (
          <button
            key={word}
            type="button"
            aria-label={`Remove ${word} from the blocked words`}
            onClick={() => {
              onChange(words.filter(other => other !== word));
              input.current?.focus({ preventScroll: true });
            }}
            className="flex h-9 max-w-full items-center gap-1.5 rounded-chip bg-raised pr-2 pl-3 text-[0.875rem] transition-colors duration-150 hover:bg-[#312f29]"
          >
            <span className="truncate">{word}</span>
            <Icon icon={Cancel01Icon} size={14} className="shrink-0 text-text-2" />
          </button>
        ))}
        <input
          ref={input}
          id={id}
          value={draft}
          onChange={event => {
            setDraft(event.target.value);
            setProblem('');
          }}
          maxLength={MAX_LENGTH}
          aria-invalid={!!problem}
          aria-describedby={`${id}-problem`}
          placeholder="Add a word to block"
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          enterKeyHint="done"
          className="h-9 min-w-40 flex-1 bg-transparent px-2.5 text-base outline-none placeholder:text-text-3 md:text-[0.9375rem]"
        />
      </div>
      <p
        id={`${id}-problem`}
        role="alert"
        className={cn('text-[0.8125rem] leading-snug text-error', problem && 'mt-1.5')}
      >
        {problem}
      </p>
    </form>
  );
};

export const Chat = () => {
  const [established, setEstablished] = useState(false);
  const [words, setWords] = useState(['prize*']);
  const [timedOut, setTimedOut] = useState<string[]>([]);

  // The same order of checks as on the server.
  const refusal = (person: Person): Reason | null => {
    if (person.moderator) return null;
    if (blocks(words, person.text)) return 'blocked';
    if (established && person.minutes < 15) return 'tooNew';
    return timedOut.includes(person.name) ? 'timedOut' : null;
  };
  const told = order.filter(reason => people.some(person => refusal(person) === reason));
  const sent = people.filter(person => refusal(person) === null).length;

  return (
    <div className="flex flex-1 flex-col">
      <div className="grid gap-x-8 gap-y-3 border-y py-4 sm:grid-cols-2">
        <Words words={words} onChange={setWords} />
        <Switch
          label="Established users only"
          hint="New visitors can only read for their first 15 minutes"
          checked={established}
          onChange={setEstablished}
        />
      </div>
      <ul className="flex flex-1 flex-col divide-y">
        {people.map(person => {
          const { name, color, about, text, moderator } = person;
          const refused = refusal(person) !== null;
          const out = timedOut.includes(name);
          return (
            <li
              key={name}
              className="grid flex-1 grid-cols-[minmax(0,1fr)_auto] content-center items-center gap-x-4 py-2.5"
            >
              <div className="min-w-0">
                <p className="flex flex-wrap items-baseline gap-x-2.5 leading-snug">
                  <span className={cn('font-semibold', color)}>{name}</span>
                  <span className="text-[0.8125rem] text-text-2">
                    {out ? 'Timed out, 10 minutes left' : about}
                  </span>
                </p>
                <p
                  className={cn(
                    'mt-0.5 leading-snug transition-colors duration-280',
                    refused && 'text-text-3 line-through',
                  )}
                >
                  {text}
                </p>
              </div>
              <div className="flex flex-col items-end text-[0.8125rem] text-text-2">
                {(refused || moderator) && <span>{refused ? 'Not sent' : 'Sent'}</span>}
                {(out || !(refused || moderator)) && (
                  <button
                    data-script
                    type="button"
                    aria-label={out ? `End the timeout of ${name}` : `Time out ${name}`}
                    onClick={() =>
                      setTimedOut(now =>
                        out ? now.filter(other => other !== name) : [...now, name],
                      )
                    }
                    className={cn(
                      '-mr-3 h-11 rounded-full px-3 font-medium transition-[background-color,color,transform] duration-150 hover:bg-wash hover:text-text active:scale-[0.97] md:h-9',
                      out && '-my-1.5',
                    )}
                  >
                    {out ? 'End timeout' : 'Time out'}
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
      <div className="grid border-t pt-4">
        <AnimatePresence initial={false} mode="popLayout">
          <motion.div
            key={told.join()}
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
            className="text-[0.875rem] text-text-2 sm:min-h-16"
          >
            {told.length === 0 ? (
              'Everyone who opens your page can write.'
            ) : (
              <>
                <p className="mb-0.5 font-medium text-text">What the server tells them</p>
                {told.map(reason => (
                  <p key={reason}>{answers[reason]}</p>
                ))}
              </>
            )}
          </motion.div>
        </AnimatePresence>
      </div>
      <p role="status" className="sr-only">
        Messages sent: {sent} of {people.length}. People timed out: {timedOut.length}.
      </p>
    </div>
  );
};
