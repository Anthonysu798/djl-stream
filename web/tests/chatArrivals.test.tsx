import { ReactNode } from 'react';
import { render } from '@testing-library/react';
import { ChatContainer } from '../components/chat/ChatContainer/ChatContainer';
import { countRuns } from '../components/chat/ChatContainer/messageRuns';
import { ChatMessage } from '../interfaces/chat-message.model';
import { MessageType } from '../interfaces/socket-events';

jest.mock('next-export-i18n', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));
// Its sanitizer comes as an ES module, which jest does not load.
jest.mock('../components/chat/ChatTextField/ChatTextField', () => ({ ChatTextField: () => null }));

type ListProps = {
  data: ChatMessage[];
  itemContent: (index: number, message: ChatMessage) => ReactNode;
};

// jsdom has no layout, so the real list would not render any rows.
jest.mock('react-virtuoso', () => ({
  Virtuoso: jest.requireActual('react').forwardRef(
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    ({ data, itemContent }: ListProps, _ref: unknown) =>
      data.map((message, index) => <div key={message.id}>{itemContent(index, message)}</div>),
  ),
}));

const message = (second: number, type = MessageType.CHAT_ACTION, author = 'someone') =>
  ({
    id: `m${second}`,
    type,
    timestamp: new Date(second * 1000),
    body: `message ${second}`,
    user: { id: author, displayName: author, displayColor: 1 },
  }) as unknown as ChatMessage;

const chat = (...seconds: number[]) => (
  <ChatContainer
    messages={seconds.map(second => message(second))}
    usernameToHighlight="someone"
    chatUserId="me"
    isModerator={false}
    showInput={false}
    chatAvailable
  />
);

const entering = (container: HTMLElement) =>
  [...container.querySelectorAll('.entering')].map(row => row.textContent);

describe('rows that enter the chat', () => {
  it('are the new ones, wherever they were added and whatever went away', () => {
    const { container, rerender } = render(chat(1, 2, 5));
    expect(entering(container)).toEqual([]);

    rerender(chat(1, 3, 5));
    expect(entering(container)).toEqual(['message 3']);
  });

  it('do not animate as a backlog', () => {
    const { container, rerender } = render(chat(1, 2));
    rerender(chat(1, 2, 3, 4, 5, 6));
    expect(entering(container)).toEqual([]);
  });
});

describe('countRuns', () => {
  const by = (author: string, ...seconds: number[]) =>
    seconds.map(second => message(second, MessageType.CHAT, author));

  it('counts messages in a row by one author, and starts again after eight', () => {
    const messages = [...by('a', 1, 2), ...by('b', 3), ...by('a', 4, 5, 6, 7, 8, 9, 10, 11, 12)];
    expect(countRuns(messages)).toEqual([1, 2, 1, 1, 2, 3, 4, 5, 6, 7, 8, 1]);
  });

  it('starts again after two minutes, and after anything that is not chat', () => {
    const messages = [...by('a', 1, 121, 242), message(243), ...by('a', 244)];
    expect(countRuns(messages)).toEqual([1, 2, 1, 1, 1]);
  });

  it('gives the same answer when it continues from an earlier list', () => {
    const messages = [...by('a', 1, 2, 3), ...by('b', 4, 5), ...by('a', 6)];
    const lists = [
      messages,
      [...messages, ...by('a', 7)],
      messages.slice(1),
      messages.filter(({ id }) => id !== 'm3'),
      [],
    ];
    const last = { messages, runs: countRuns(messages) };
    lists.forEach(list => expect(countRuns(list, last)).toEqual(countRuns(list)));
  });

  it('reads only what is new', () => {
    const messages = by('a', 1, 2, 3);
    const last = { messages, runs: [1, 5, 6] };
    expect(countRuns([...messages, ...by('a', 4)], last)).toEqual([1, 5, 6, 7]);
  });
});
