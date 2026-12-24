export type Step = 'send' | 'hide' | 'rename' | 'restart';

export type Message = {
  kind: 'message';
  id: string;
  author: string;
  color: string;
  text: string;
  own?: boolean;
  hidden?: boolean;
};

type Action = { kind: 'action'; id: string; text: string; strong?: string };

export type Entry = Message | Action;

export type State = {
  live: boolean;
  startedAt: number | null;
  title: string;
  entries: Entry[];
  // How many were watching, from the start of this stream until now.
  audience: number[];
  // Players take a moment to report back after a stream starts.
  measured: boolean;
  done: Step[];
  news: string;
  // Goes up when the demo starts over, so that fields forget their drafts.
  round: number;
  count: number;
};

export const SERVER = 'Lamplight Radio';
export const YOU = 'zen-archimedes';
export const TITLE_LIMIT = 100;
export const MESSAGE_LIMIT = 300;
const KEPT = 40;

const people = {
  Marlow: 'var(--color-user-5)',
  'win-big-now': 'var(--color-user-1)',
  'ines k': 'var(--color-user-2)',
  [YOU]: 'var(--color-user-3)',
} as const;

export type Person = keyof typeof people;
export const colorOf = (person: Person) => people[person];

const seed = (id: string, author: Person, text: string): Message => ({
  kind: 'message',
  id,
  author,
  color: people[author],
  text,
});

export const initial: State = {
  live: true,
  startedAt: null,
  title: 'Side B: two hours of dub and tape loops',
  entries: [
    seed('s1', 'ines k', 'that last transition was so smooth'),
    seed('s2', 'Marlow', 'turning the lights off for this one'),
    seed('s3', 'win-big-now', 'cheap followers at spam.example'),
  ],
  audience: [1, 2, 2, 3, 4],
  measured: true,
  done: [],
  news: 'Try the four things above, in any order.',
  round: 0,
  count: 0,
};

export type Event =
  | { type: 'opened'; at: number }
  | { type: 'said'; author: Person; text: string }
  | { type: 'visibility'; id: string; hidden: boolean }
  | { type: 'renamed'; title: string }
  | { type: 'ended' }
  | { type: 'started'; at: number }
  | { type: 'joined'; watching: number }
  | { type: 'measured' }
  | { type: 'reset'; at: number };

const finish = (state: State, step: Step) =>
  state.done.includes(step) ? state.done : [...state.done, step];

const withEntry = (state: State, entry: Omit<Message, 'id'> | Omit<Action, 'id'>) => {
  const count = state.count + 1;
  return {
    count,
    entries: [...state.entries, { ...entry, id: `e${count}` } as Entry].slice(-KEPT),
  };
};

export const reduce = (state: State, event: Event): State => {
  switch (event.type) {
    case 'opened':
      return { ...state, startedAt: event.at };
    case 'said': {
      if (!state.live) return state;
      const own = event.author === YOU;
      return {
        ...state,
        ...withEntry(state, {
          kind: 'message',
          author: event.author,
          color: colorOf(event.author),
          text: event.text,
          own,
        }),
        done: own ? finish(state, 'send') : state.done,
        news: own ? 'Sent. Your message is in the admin too.' : `${event.author} wrote in chat.`,
      };
    }
    case 'visibility': {
      const message = state.entries.find(entry => entry.id === event.id);
      if (message?.kind !== 'message') return state;
      return {
        ...state,
        entries: state.entries.map(entry =>
          entry.id === event.id ? { ...entry, hidden: event.hidden } : entry,
        ),
        done: event.hidden ? finish(state, 'hide') : state.done,
        news: event.hidden
          ? `The message from ${message.author} is gone from the viewer page.`
          : `The message from ${message.author} is back on the viewer page.`,
      };
    }
    case 'renamed':
      return {
        ...state,
        ...withEntry(state, {
          kind: 'action',
          text: 'Stream title changed to',
          strong: event.title,
        }),
        title: event.title,
        done: finish(state, 'rename'),
        news: 'Viewers see the new title.',
      };
    case 'ended':
      return {
        ...state,
        ...withEntry(state, { kind: 'action', text: 'The stream is ending.' }),
        live: false,
        startedAt: null,
        audience: [],
        measured: false,
        news: 'Off air. Viewers see that the stream is offline.',
      };
    case 'started':
      return {
        ...state,
        ...withEntry(state, {
          kind: 'action',
          text: 'Stay tuned, the stream is',
          strong: 'starting',
        }),
        live: true,
        startedAt: event.at,
        audience: [1],
        done: finish(state, 'restart'),
        news: 'On air again.',
      };
    case 'joined':
      return state.live ? { ...state, audience: [...state.audience, event.watching] } : state;
    case 'measured':
      return state.live ? { ...state, measured: true } : state;
    case 'reset':
      return {
        ...initial,
        startedAt: event.at,
        round: state.round + 1,
        news: 'Started over. Try the four things above.',
      };
    default:
      return state;
  }
};
