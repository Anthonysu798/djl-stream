import { ReactNode, useEffect } from 'react';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { ChatContainer } from '../components/chat/ChatContainer/ChatContainer';
import {
  ChatUserMessage,
  MessageMenuProps,
} from '../components/chat/ChatUserMessage/ChatUserMessage';
import { ChatMessage } from '../interfaces/chat-message.model';
import { MessageType } from '../interfaces/socket-events';

// Its sanitizer comes as an ES module, which jest does not load.
const mockField = jest.fn(() => null);
jest.mock('../components/chat/ChatTextField/ChatTextField', () => ({
  ChatTextField: jest.requireActual('react').memo(() => mockField()),
}));

const mockDrawn = jest.fn();
jest.mock('../components/chat/ChatActionMessage/ChatActionMessage', () => ({
  ChatActionMessage: ({ body }: { body: string }) => {
    mockDrawn(body);
    return <p>{body}</p>;
  },
}));

type ListProps = {
  data: ChatMessage[];
  itemContent: (index: number, message: ChatMessage) => ReactNode;
  computeItemKey?: (index: number, message: ChatMessage) => string;
};

// jsdom has no layout, so the real list would not render any rows. Like this one it
// has the place as the key unless it is told another.
jest.mock('react-virtuoso', () => ({
  Virtuoso: jest.requireActual('react').forwardRef(
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    ({ data, itemContent, computeItemKey = String }: ListProps, _ref: unknown) =>
      data.map((message, index) => (
        <div key={computeItemKey(index, message)}>{itemContent(index, message)}</div>
      )),
  ),
}));

const message = (id: string, type = MessageType.CHAT_ACTION) =>
  ({
    id,
    type,
    timestamp: new Date(),
    body: `message ${id}`,
    user: { id: 'u1', displayName: 'bea', displayColor: 1, createdAt: new Date() },
  }) as unknown as ChatMessage;

test('a new message draws its own row, and nothing that was there', () => {
  const chat = (messages: ChatMessage[]) => (
    <ChatContainer
      messages={messages}
      usernameToHighlight="anna"
      chatUserId="me"
      isModerator={false}
      chatAvailable
    />
  );
  const before = [message('1'), message('2'), message('3')];
  const { rerender } = render(chat(before));
  mockDrawn.mockClear();
  mockField.mockClear();

  rerender(chat([...before, message('4')]));
  expect(mockDrawn.mock.calls).toEqual([['message 4']]);
  expect(mockField).not.toHaveBeenCalled();
});

test('the menu of a message is made when somebody opens it, and holds the chat still', () => {
  const onHold = jest.fn();
  const made = jest.fn();
  const Menu = ({ startsOpen, onBusy }: MessageMenuProps) => {
    made(startsOpen);
    useEffect(() => onBusy(true), []);
    return <p>the menu</p>;
  };
  const { unmount } = render(
    <ChatUserMessage
      message={message('1', MessageType.CHAT)}
      showModeratorMenu
      messageMenu={Menu}
      highlightString="anna"
      sentBySelf={false}
      sameUserAsLast={false}
      isAuthorModerator={false}
      isAuthorAuthenticated
      isAuthorBot={false}
      onHold={onHold}
    />,
  );
  expect(made).not.toHaveBeenCalled();
  expect(onHold).not.toHaveBeenCalled();

  fireEvent.click(screen.getByRole('button', { name: 'Moderate bea' }));
  expect(made).toHaveBeenCalledWith(true);
  expect(onHold).toHaveBeenLastCalledWith('1', true);
  unmount();
  expect(onHold).toHaveBeenLastCalledWith('1', false);
});

describe('people who can only report', () => {
  const chatMessage = (id: string, user = 'bea') => {
    const base = message(id, MessageType.CHAT);
    return { ...base, user: { ...base.user, id: `u-${user}`, displayName: user } } as ChatMessage;
  };
  const menuOf = (name: string) =>
    screen.queryAllByRole('button', { name: `More about the message from ${name}` });

  test('have the menu on the messages of others, and one stop for the Tab key', () => {
    render(
      <ChatContainer
        messages={[chatMessage('1'), chatMessage('2'), chatMessage('3', 'anna')]}
        usernameToHighlight="anna"
        chatUserId="u-anna"
        isModerator={false}
        canReport
        messageMenu={() => null}
        chatAvailable
      />,
    );
    expect(menuOf('anna')).toHaveLength(0);
    expect(menuOf('bea').map(({ tabIndex }) => tabIndex)).toEqual([-1, 0]);
    // Whoever is at a message can go to the others from there.
    act(() => menuOf('bea')[1].focus());
    expect(menuOf('bea').map(({ tabIndex }) => tabIndex)).toEqual([0, 0]);
  });

  test('get it with a tap where nothing can hover, for a while', () => {
    jest.useFakeTimers();
    const { matchMedia } = window;
    window.matchMedia = ((query: string) => ({
      matches: query === '(hover: none)',
    })) as unknown as typeof window.matchMedia;
    const onHold = jest.fn();
    const { container } = render(
      <ChatUserMessage
        message={chatMessage('1')}
        showModeratorMenu={false}
        canReport
        messageMenu={() => null}
        highlightString="anna"
        sentBySelf={false}
        sameUserAsLast={false}
        isAuthorModerator={false}
        isAuthorAuthenticated
        isAuthorBot={false}
        onHold={onHold}
      />,
    );
    const row = container.querySelector('.chat-message_user');
    fireEvent.click(screen.getByText('message 1'));
    expect(row).toHaveClass('picked');
    expect(onHold).toHaveBeenLastCalledWith('1', true);
    act(() => jest.advanceTimersByTime(4000));
    expect(row).not.toHaveClass('picked');
    expect(onHold).toHaveBeenLastCalledWith('1', false);

    fireEvent.click(screen.getByText('message 1'));
    fireEvent.pointerDown(document.body);
    expect(row).not.toHaveClass('picked');
    window.matchMedia = matchMedia;
    jest.useRealTimers();
  });
});

// A dialog to ban somebody is part of the row.
test('what is open in a row stays with its message when one above it goes', () => {
  const Menu = ({ message: of }: MessageMenuProps) => <p>about {of.id}</p>;
  const chat = (messages: ChatMessage[]) => (
    <ChatContainer
      messages={messages}
      usernameToHighlight="anna"
      chatUserId="me"
      isModerator
      messageMenu={Menu}
      chatAvailable
    />
  );
  const all = ['1', '2', '3', '4'].map(id => message(id, MessageType.CHAT));
  const { rerender } = render(chat(all));
  fireEvent.click(screen.getAllByRole('button', { name: /bea/ })[2]);
  expect(screen.getByText('about 3')).toBeTruthy();
  rerender(chat(all.filter(({ id }) => id !== '1')));
  expect(screen.getByText('about 3')).toBeTruthy();
  expect(screen.queryByText('about 4')).toBeNull();
});
