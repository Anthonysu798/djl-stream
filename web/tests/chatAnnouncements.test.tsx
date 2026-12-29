import { ReactNode } from 'react';
import { act, render, screen } from '@testing-library/react';
import { createStore, Provider } from 'jotai';
import { ChatContainer } from '../components/chat/ChatContainer/ChatContainer';
import { formatClock, formatTimestamp } from '../components/chat/ChatUserMessage/messageFmt';
import { websocketServiceAtom } from '../components/stores/chatAtoms';
import { ChatMessage } from '../interfaces/chat-message.model';
import { MessageType } from '../interfaces/socket-events';
import WebsocketService from '../services/websocket-service';

// Its sanitizer comes as an ES module, which jest does not load.
jest.mock('../components/chat/ChatTextField/ChatTextField', () => ({ ChatTextField: () => null }));
// These draw on a canvas.
jest.mock('../components/chat/ChatContainer/ChatPlaceholder', () => ({
  ChatPlaceholder: () => null,
}));
jest.mock('../components/ui/Loader/Loader', () => ({ Loader: () => null }));
type ListProps = {
  data: ChatMessage[];
  itemContent: (index: number, message: ChatMessage) => ReactNode;
};
// jsdom has no layout, so the real list would not render any rows.
jest.mock('react-virtuoso', () => ({
  Virtuoso: jest
    .requireActual('react')
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    .forwardRef(({ data }: ListProps, _ref: unknown) => (
      // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
      <div data-virtuoso-scroller tabIndex={0}>
        {data.length} rows <button type="button">menu</button>
      </div>
    )),
}));

let lastId = 0;
const write = (name: string, body: string, type = MessageType.CHAT) => {
  lastId += 1;
  return {
    id: `m${lastId}`,
    type,
    body,
    timestamp: new Date(),
    user: { id: `u-${name}`, displayName: name, displayColor: 1 },
  } as unknown as ChatMessage;
};

describe('what a screen reader hears of the chat', () => {
  const store = createStore();
  const chat = (messages: ChatMessage[], more = {}) => (
    <Provider store={store}>
      <ChatContainer
        messages={messages}
        usernameToHighlight="ana"
        chatUserId="u-ana"
        isModerator={false}
        chatAvailable
        inputDisabledPlaceholder="Chat is disabled"
        {...more}
      />
    </Provider>
  );
  // The one of the timeout comes before it.
  const spoken = () => screen.getAllByRole('status').at(-1).textContent;
  const wait = (time: number) => act(() => jest.advanceTimersByTime(time));

  beforeEach(() => {
    jest.useFakeTimers();
    store.set(websocketServiceAtom, null);
  });
  afterEach(() => jest.useRealTimers());

  it('is nothing of what others say to each other', () => {
    let messages = [write('bea', 'hello'), write('carl', 'hi ana, from before')];
    const { rerender } = render(chat([]));
    rerender(chat(messages));
    expect(spoken()).toBe('');
    for (let i = 0; i < 40; i += 1) {
      messages = [...messages, write('bea', `banana number ${i}`)];
      rerender(chat(messages));
      wait(200);
      expect(spoken()).toBe('');
    }
  });

  it('is a mention, and in a storm of them only the latest every few seconds', () => {
    let messages = [write('bea', 'hello')];
    const { rerender } = render(chat(messages));
    const heard: string[] = [];
    for (let i = 0; i < 30; i += 1) {
      messages = [...messages, write('bea', `<p>ANA, number ${i}</p>`)];
      rerender(chat(messages));
      if (spoken() && spoken() !== heard.at(-1)) heard.push(spoken());
      wait(500);
      if (spoken() && spoken() !== heard.at(-1)) heard.push(spoken());
    }
    expect(heard).toEqual([
      'bea said ANA, number 0',
      'bea said ANA, number 9',
      'bea said ANA, number 19',
      'bea said ANA, number 29',
    ]);
    // Nothing is left to be found later.
    wait(10_000);
    expect(spoken()).toBe('');
  });

  it('is that a message of theirs was hidden, not that it was too old', () => {
    const [first, own, last] = [write('bea', 'a'), write('ana', 'b'), write('bea', 'c')];
    const { rerender } = render(chat([own, first, last]));
    rerender(chat([first, last]));
    expect(spoken()).toBe('');

    rerender(chat([first, own, last]));
    rerender(chat([first, last]));
    expect(spoken()).toBe('Message hidden');
  });

  it('is the answer to something they sent, not a word to everybody', () => {
    const messages = [write('bea', 'hello')];
    const { rerender } = render(chat(messages));
    const action = write('', 'The stream is ending.', MessageType.CHAT_ACTION);
    rerender(chat([...messages, action]));
    expect(spoken()).toBe('');

    act(() =>
      store.set(websocketServiceAtom, {
        lastSentAt: Date.now(),
        isConnected: () => true,
      } as WebsocketService),
    );
    const answer = write('', '<p>You are <b>timed out</b>.</p>', MessageType.CHAT_ACTION);
    rerender(chat([...messages, action, answer]));
    expect(spoken()).toBe('You are timed out.');
  });

  it('is whether they may write, once that changes', () => {
    const { rerender } = render(chat([], { inputEnabled: false }));
    rerender(chat([], { inputEnabled: true }));
    expect(spoken()).toBe('');
    rerender(chat([], { inputEnabled: false }));
    expect(spoken()).toBe('Chat is disabled');
    rerender(chat([], { inputEnabled: true }));
    expect(spoken()).toBe('Chat is disabled');
    wait(5000);
    expect(spoken()).toBe('You can write again.');
  });

  it('is the latest message from time to time while the focus is on the list', () => {
    const before = [write('bea', 'hello')];
    const { rerender } = render(chat(before));
    const list = screen.getByText(/rows/);
    const say = (...more: ChatMessage[]) => {
      before.push(...more);
      rerender(chat([...before]));
    };
    say(write('bea', 'nobody is at the list'));
    expect(spoken()).toBe('');

    act(() => list.focus());
    say(write('bea', 'one'));
    expect(spoken()).toBe('bea said one');
    say(write('bea', 'two'));
    say(write('carl', 'three'));
    expect(spoken()).toBe('bea said one');
    wait(5000);
    expect(spoken()).toBe('carl said three');
    wait(5000);
    say(write('ana', 'my own'));
    expect(spoken()).toBe('');

    // Somebody at the menu of a message is busy with that.
    act(() => screen.getByRole('button', { name: 'menu' }).focus());
    say(write('bea', 'four'));
    expect(spoken()).toBe('');
  });

  it('leaves the list itself quiet', () => {
    render(chat([write('bea', 'hello')]));
    expect(screen.getByRole('log')).toHaveAttribute('aria-live', 'off');
  });
});

describe('the time of a message', () => {
  const longAgo = new Date(2026, 0, 11, 15, 4, 5);

  it('is written the way of the language of the site', () => {
    expect(formatClock(longAgo, 'de')).toBe('15:04');
    expect(formatClock(longAgo, 'en')).toMatch(/^3:04\sPM$/);
    expect(formatTimestamp(longAgo, 'de')).toBe('11.01.2026, 15:04');
    expect(formatTimestamp(longAgo, 'fr')).toMatch(/^11 janv\. 2026/);
    expect(formatTimestamp(new Date(), 'de')).toMatch(/^\d\d:\d\d:\d\d$/);
  });

  it('is nothing without a date', () => {
    expect(formatClock(undefined, 'en')).toBe('');
    expect(formatTimestamp(undefined, 'en')).toBe('');
  });
});
