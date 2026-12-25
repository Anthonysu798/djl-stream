import { ReactNode, useEffect } from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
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
};

// jsdom has no layout, so the real list would not render any rows.
jest.mock('react-virtuoso', () => ({
  Virtuoso: jest.requireActual('react').forwardRef(
    // eslint-disable-next-line @typescript-eslint/no-unused-vars
    ({ data, itemContent }: ListProps, _ref: unknown) =>
      data.map((message, index) => <div key={message.id}>{itemContent(index, message)}</div>),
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
