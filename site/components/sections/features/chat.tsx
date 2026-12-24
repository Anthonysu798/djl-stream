'use client';

import { AnimatePresence, motion } from 'motion/react';
import { useState } from 'react';
import { cn } from '@/lib/cn';
import { Switch } from './controls';

type Person = {
  name: string;
  color: string;
  about: string;
  text: string;
  minutes: number;
  signedIn: boolean;
  moderator?: boolean;
};

const people: Person[] = [
  {
    name: 'Marlow',
    color: 'text-user-5',
    about: 'Moderator',
    text: 'evening all, the set starts in a minute',
    minutes: 90_000,
    signedIn: true,
    moderator: true,
  },
  {
    name: 'ines k',
    color: 'text-user-2',
    about: 'Signed in, here since March',
    text: 'made it in time for side B',
    minutes: 90_000,
    signedIn: true,
  },
  {
    name: 'tapehead',
    color: 'text-user-3',
    about: 'Here since last week',
    text: 'what pressing is it?',
    minutes: 9_000,
    signedIn: false,
  },
  {
    name: 'quiet-harbor',
    color: 'text-user-4',
    about: 'First visit, 6 minutes ago',
    text: 'found this by accident, staying for the next one',
    minutes: 6,
    signedIn: false,
  },
  {
    name: 'win-big-now',
    color: 'text-user-1',
    about: 'First visit, 1 minute ago',
    text: 'free prizes, click the link on my page',
    minutes: 1,
    signedIn: false,
  },
];

// The two answers the server gives, in its own words.
const TOO_NEW =
  'You have not been an established chat participant long enough to take part in chat. Please enjoy the stream and try again later.';
const SIGN_IN = 'Authentication is required to participate in chat.';

export const Chat = () => {
  const [established, setEstablished] = useState(true);
  const [signIn, setSignIn] = useState(false);

  // The same order of checks as on the server.
  const refusal = (person: Person) => {
    if (person.moderator) return null;
    if (established && person.minutes < 15) return TOO_NEW;
    return signIn && !person.signedIn ? SIGN_IN : null;
  };
  const answers = [...new Set(people.map(refusal).filter(answer => answer !== null))];

  return (
    <div className="flex flex-1 flex-col">
      <div className="grid gap-x-8 gap-y-2 border-y py-3 sm:grid-cols-2">
        <Switch
          label="Established users only"
          hint="People here for less than 15 minutes can read"
          checked={established}
          onChange={setEstablished}
        />
        <Switch
          label="Require sign-in"
          hint="Everyone else can read"
          checked={signIn}
          onChange={setSignIn}
        />
      </div>
      <ul className="mt-5 grid gap-5" aria-live="polite">
        {people.map(person => {
          const refused = refusal(person) !== null;
          return (
            <li key={person.name} className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-4">
              <div className="min-w-0">
                <p className="flex flex-wrap items-baseline gap-x-2.5 leading-snug">
                  <span className={cn('font-semibold', person.color)}>{person.name}</span>
                  <span className="text-[0.8125rem] text-text-2">{person.about}</span>
                </p>
                <p
                  className={cn(
                    'mt-0.5 transition-colors duration-280',
                    refused && 'text-text-3 line-through',
                  )}
                >
                  {person.text}
                </p>
              </div>
              <span className="self-center text-[0.8125rem] text-text-2">
                {refused ? 'Not sent' : 'Sent'}
              </span>
            </li>
          );
        })}
      </ul>
      <div className="mt-auto grid pt-7" aria-live="polite">
        <AnimatePresence initial={false} mode="popLayout">
          <motion.div
            key={answers.join()}
            initial={{ opacity: 0, y: 6 }}
            animate={{ opacity: 1, y: 0 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
            className="rounded-control bg-bg p-4 text-[0.875rem] text-text-2 sm:min-h-29"
          >
            {answers.length === 0 ? (
              'Everyone who opens your page can write.'
            ) : (
              <>
                <p className="mb-1 text-text-3">What the server tells them</p>
                {answers.map(answer => (
                  <p key={answer}>{answer}</p>
                ))}
              </>
            )}
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
};
