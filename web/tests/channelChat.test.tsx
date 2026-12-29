import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { ChannelChat } from '../components/platform/channel/ChannelChat';
import { Session } from '../components/platform/session';
import { ToastStackProvider } from '../components/arc/toast-stack/toast-stack';
import { ChatContainerProps } from '../components/chat/ChatContainer/ChatContainer';
import { MessageType } from '../interfaces/socket-events';
import { platformApi } from '../services/platform-api';

const mockSession = { known: true, refresh: jest.fn() } as unknown as Session;
jest.mock('../components/platform/session', () => ({ useSession: () => ({ ...mockSession }) }));
jest.mock('../services/platform-api', () => ({
  ...jest.requireActual('../services/platform-api'),
  platformApi: {
    getChannelChat: jest.fn(async () => []),
    hideChannelMessages: jest.fn(async () => undefined),
    banFromChannel: jest.fn(async () => undefined),
    unbanFromChannel: jest.fn(async () => undefined),
    reportChannel: jest.fn(async () => undefined),
  },
}));

type Socket = {
  token: string;
  channel: string;
  isShutdown: boolean;
  handleMessage?: (message: object) => void;
};
const mockSockets: Socket[] = [];
jest.mock('../services/websocket-service', () => ({
  __esModule: true,
  default: jest.fn().mockImplementation(function socket(
    this: Socket & { shutdown: () => void },
    token: string,
    _path: string,
    _host: string,
    channel: string,
  ) {
    this.token = token;
    this.channel = channel;
    this.isShutdown = false;
    this.shutdown = () => {
      this.isShutdown = true;
    };
    mockSockets.push(this);
  }),
}));

// The list and the editor need a browser that lays out. What they are given is
// what counts here.
let shown: ChatContainerProps;
jest.mock('../components/chat/ChatContainer/ChatContainer', () => ({
  ChatContainer: (props: ChatContainerProps) => {
    shown = props;
    const { messages, messageMenu: Menu, isModerator, canReport, notice, insteadOfField } = props;
    return (
      <>
        <ul>
          {messages.map(message => (
            <li key={message.id}>
              {message.body}
              {(isModerator || canReport) && <Menu message={message} />}
            </li>
          ))}
        </ul>
        {notice}
        {insteadOfField}
      </>
    );
  },
}));

const rules = {
  protection: 'medium',
  slowModeSeconds: 0,
  followersOnlyMinutes: -1,
  minAccountAgeMinutes: 0,
  minLevel: 0,
  allowLinks: true,
  rules: '',
};

const follow = { isFollowing: false, busy: false, toggle: jest.fn() };
const chat = (id = 'c1', handle = 'nightowl') => (
  <ToastStackProvider>
    <ChannelChat channel={{ id, handle }} follow={follow} />
  </ToastStackProvider>
);

const socket = () => mockSockets[mockSockets.length - 1];
const say = (message: object) => act(() => socket().handleMessage(message));
const room = (more: object = {}) =>
  say({ type: MessageType.CHAT_ROOM, canChat: true, rules, ...more });
const write = (id: string, name: string, body: string, more: object = {}) =>
  say({
    type: MessageType.CHAT,
    id,
    body,
    timestamp: new Date().toISOString(),
    user: { id: `u-${name}`, displayName: name, displayColor: 1, level: 3, ...more },
  });

const signIn = (username?: string, chatAccessToken?: string) =>
  Object.assign(mockSession, { account: username && { username }, chatAccessToken });

beforeEach(() => {
  mockSockets.length = 0;
  jest.clearAllMocks();
  signIn('anna', 'token-a');
});

test('a guest reads, and is asked to sign in with the way back', async () => {
  signIn();
  render(chat());
  room({ canChat: false, code: 'signed_out' });
  write('m1', 'bea', 'hello');

  expect(socket()).toMatchObject({ token: '', channel: 'c1' });
  expect(screen.getByText('hello')).toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Sign in to chat' })).toHaveAttribute(
    'href',
    '/signin?next=%2Fnightowl',
  );
  expect(mockSession.refresh).not.toHaveBeenCalled();
});

test('two channels never share messages, people or a connection', async () => {
  const { rerender } = render(chat('c1', 'nightowl'));
  room();
  write('m1', 'bea', 'in the first room');
  const first = socket();

  rerender(chat('c2', 'tokyo'));
  expect(first.isShutdown).toBe(true);
  expect(socket().channel).toBe('c2');
  expect(screen.queryByText('in the first room')).toBeNull();

  // What the first connection still had to say belongs nowhere.
  act(() => first.handleMessage({ type: MessageType.CHAT, id: 'late', body: 'too late' }));
  expect(screen.queryByText('too late')).toBeNull();
  await waitFor(() => expect(platformApi.getChannelChat).toHaveBeenLastCalledWith('tokyo'));
});

describe('the rules before somebody writes', () => {
  const strict = {
    ...rules,
    followersOnlyMinutes: 10,
    slowModeSeconds: 30,
    minLevel: 5,
    allowLinks: false,
  };
  const listed = () => screen.getAllByRole('listitem').map(item => item.textContent);

  test('are all there for a guest', () => {
    signIn();
    render(chat());
    room({ canChat: false, code: 'signed_out', rules: strict });
    expect(listed()).toEqual([
      'Followers for 10 minutes or longer',
      'Level 5 or higher',
      'One message every 30 seconds',
      'No links',
    ]);
  });

  test('leave out what somebody who may write has met', () => {
    render(chat());
    room({ rules: strict });
    expect(listed()).toEqual(['One message every 30 seconds', 'No links']);
  });

  test('say in which mode the chat is to the people who run it', () => {
    render(chat());
    room({ role: 'moderator', rules: strict });
    expect(listed()).toHaveLength(4);
  });
});

test('a refused message comes back with the reason, until it is changed', () => {
  render(chat());
  room();
  act(() => shown.field.onSend('see http://x.y'));
  say({ type: MessageType.CHAT_REFUSED, code: 'links' });

  expect(shown.field.returned).toEqual({ html: 'see http://x.y' });
  expect(screen.getByText(/^Links are not allowed here/)).toBeInTheDocument();
  expect(shown.announcement.text).toMatch(/^Links are not allowed here/);
  expect(shown.field.onHold).toBe(false);

  act(() => shown.field.onEdit());
  expect(screen.queryByText(/^Links are not allowed here/)).toBeNull();
});

test('the answer to the second of two messages brings back the second', () => {
  render(chat());
  room();
  act(() => {
    shown.field.onSend('first');
    shown.field.onSend('second');
  });
  write('m1', 'anna', 'first');
  say({ type: MessageType.CHAT_REFUSED, code: 'spam' });
  expect(shown.field.returned).toEqual({ html: 'second' });
});

describe('slow mode', () => {
  beforeEach(() => jest.useFakeTimers());
  afterEach(() => jest.useRealTimers());

  const slow = { rules: { ...rules, slowModeSeconds: 10, allowLinks: false } };

  test('counts down after each message, and only for viewers', () => {
    render(chat());
    room(slow);
    write('m1', 'anna', 'hello');
    expect(shown.field.onHold).toBe(true);
    expect(screen.getByRole('timer')).toHaveTextContent('0:10');
    // It stands where its rule was.
    expect(screen.queryByText('One message every 10 seconds')).toBeNull();
    expect(screen.getByText('No links')).toBeInTheDocument();
    act(() => jest.advanceTimersByTime(4000));
    expect(screen.getByRole('timer')).toHaveTextContent('0:06');
    act(() => jest.advanceTimersByTime(6100));
    expect(shown.field.onHold).toBe(false);
    expect(screen.queryByRole('timer')).toBeNull();

    room({ ...slow, role: 'moderator' });
    write('m2', 'anna', 'again');
    expect(shown.field.onHold).toBe(false);
  });

  test('a message that was said before does not hold up another', () => {
    render(chat());
    room();
    say({ type: MessageType.CHAT_REFUSED, code: 'repeated', retryAfter: 30 });
    expect(shown.field.onHold).toBe(false);
    say({ type: MessageType.CHAT_REFUSED, code: 'slow_mode', retryAfter: 8 });
    expect(shown.field.onHold).toBe(true);
  });
});

test('somebody who may not write hears why, and how to change it', () => {
  render(chat());
  room({
    canChat: false,
    code: 'followers_only',
    rules: { ...rules, followersOnlyMinutes: 0 },
  });
  expect(shown.inputEnabled).toBe(false);
  expect(screen.getByText('Only followers can write here.')).toBeInTheDocument();
  fireEvent.click(screen.getByRole('button', { name: 'Follow' }));
  expect(follow.toggle).toHaveBeenCalled();

  room({
    canChat: false,
    code: 'banned',
    until: new Date(Date.now() + 9.5 * 60_000).toISOString(),
  });
  expect(screen.getByText(/write again in 10 min\.$/)).toBeInTheDocument();

  // The owner has to confirm the address like everybody else.
  room({ canChat: false, code: 'email_unverified', role: 'owner' });
  expect(screen.getByRole('link', { name: 'Confirm email' })).toHaveAttribute(
    'href',
    '/verify?next=%2Fnightowl',
  );
});

test('has what changes about writing read out, once', () => {
  jest.useFakeTimers();
  render(chat());
  room();
  expect(shown.announcement).toBeUndefined();

  const until = new Date(Date.now() + 3 * 60_000).toISOString();
  room({ canChat: false, code: 'banned', until });
  const banned = shown.announcement;
  expect(banned.text).toMatch(/write again in 3 min\.$/);
  // The time goes on, and the server repeats itself. Neither is news.
  act(() => jest.advanceTimersByTime(61_000));
  room({ canChat: false, code: 'banned', until });
  expect(shown.announcement).toBe(banned);

  room();
  expect(shown.announcement.text).toBe('You can write again.');
  room({ rules: { ...rules, slowModeSeconds: 30, allowLinks: false } });
  expect(shown.announcement.text).toBe('One message every 30 seconds, No links');
  room({ role: 'moderator' });
  expect(shown.announcement.text).toBe('You are now a moderator.');
  jest.useRealTimers();
});

test('an expired token is renewed once, and a new one connects again', () => {
  const { rerender } = render(chat());
  room({ canChat: false, code: 'signed_out' });
  room({ canChat: false, code: 'signed_out' });
  expect(mockSession.refresh).toHaveBeenCalledTimes(1);

  signIn('anna', 'token-b');
  rerender(chat());
  expect(mockSockets.map(({ token }) => token)).toEqual(['token-a', 'token-b']);
  expect(mockSockets[0].isShutdown).toBe(true);
});

describe('moderation', () => {
  const openMenu = async (name: string) => {
    fireEvent.click(screen.getByRole('button', { name: `Moderate ${name}` }));
    await screen.findByText('Hide message');
  };

  test('only the people who run the chat can hide something', async () => {
    render(chat());
    room();
    write('m1', 'bea', 'hello');
    fireEvent.click(screen.getByRole('button', { name: 'More about the message from bea' }));
    expect(await screen.findByText('Report message')).toBeInTheDocument();
    expect(screen.queryByText('Hide message')).toBeNull();
    expect(screen.queryByText('Ban from this chat')).toBeNull();
    room({ role: 'moderator' });
    expect(screen.getByRole('button', { name: 'Moderate bea' })).toBeInTheDocument();
  });

  test('times somebody out for as long as was chosen', async () => {
    render(chat());
    room({ role: 'moderator' });
    write('m1', 'bea', 'hello');
    await openMenu('bea');
    fireEvent.click(screen.getByText('10 minutes'));
    await waitFor(() =>
      expect(platformApi.banFromChannel).toHaveBeenCalledWith('nightowl', 'bea', { minutes: 10 }),
    );
  });

  test('a moderator can hide what the owner wrote, but not lock them out', async () => {
    render(chat());
    room({ role: 'moderator' });
    write('m1', 'nightowl', 'my channel', { role: 'owner' });
    await openMenu('nightowl');
    expect(screen.queryByText('Ban from this chat')).toBeNull();
    fireEvent.click(screen.getByText('Hide message'));
    await waitFor(() =>
      expect(platformApi.hideChannelMessages).toHaveBeenCalledWith('nightowl', {
        ids: ['m1'],
        visible: false,
      }),
    );
  });

  test('nobody reports what they wrote themselves', async () => {
    render(chat());
    room({ role: 'moderator' });
    write('m1', 'anna', 'my words');
    await openMenu('anna');
    expect(screen.queryByText('Report message')).toBeNull();
  });

  test('a report outlives the message, and says which one it was', async () => {
    render(chat());
    room();
    write('m1', 'bea', '<p>rude <img class="emoji" alt=":frog:"></p>');
    fireEvent.click(screen.getByRole('button', { name: 'More about the message from bea' }));
    fireEvent.click(await screen.findByText('Report message'));
    const dialog = within(await screen.findByRole('dialog'));
    expect(dialog.getByText('rude :frog:')).toBeInTheDocument();
    fireEvent.click(dialog.getByLabelText('Hate or harassment'));

    // A moderator was faster.
    say({ type: MessageType.VISIBILITY_UPDATE, ids: ['m1'], visible: false });
    fireEvent.click(dialog.getByRole('button', { name: 'Send report' }));
    await waitFor(() =>
      expect(platformApi.reportChannel).toHaveBeenCalledWith('nightowl', {
        reason: 'hate',
        details: undefined,
        messageId: 'm1',
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });

  test('an embed is only for reading', () => {
    render(
      <ToastStackProvider>
        <ChannelChat channel={{ id: 'c1', handle: 'nightowl' }} />
      </ToastStackProvider>,
    );
    expect(shown.canReport).toBe(false);
  });

  test('a hidden message is gone for everybody, and back when it is shown again', () => {
    render(chat());
    room();
    write('m1', 'bea', 'hello');
    say({ type: MessageType.VISIBILITY_UPDATE, ids: ['m1'], visible: false });
    expect(screen.queryByText('hello')).toBeNull();
    say({ type: MessageType.VISIBILITY_UPDATE, ids: ['m1'], visible: true });
    expect(screen.getByText('hello')).toBeInTheDocument();
  });
});
