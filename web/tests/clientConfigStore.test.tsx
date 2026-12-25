import { render, waitFor, act } from '@testing-library/react';
import { Provider, createStore } from 'jotai';
import {
  ClientConfigStore,
  clientConfigStateAtom,
  isClientConfigLoadedAtom,
  serverStatusState,
  accessTokenAtom,
  currentUserAtom,
  chatMessagesAtom,
  chatTimeoutEndAtom,
  visibleChatMessagesSelector,
  appStateAtom,
  websocketServiceAtom,
  fatalErrorStateAtom,
  isReadingBackAtom,
  MESSAGE_LIMIT,
  MESSAGE_LIMIT_SLACK,
} from '../components/stores/ClientConfigStore';
import { ClientConfigServiceContext } from '../services/client-config-service';
import { ChatServiceContext } from '../services/chat-service';
import { ServerStatusServiceContext } from '../services/status-service';
import { makeEmptyClientConfig } from '../interfaces/client-config.model';
import { makeEmptyServerStatus } from '../interfaces/server-status.model';
import { MessageType, SocketEvent } from '../interfaces/socket-events';

type MockSocket = {
  accessToken: string;
  shutdown: jest.Mock;
  handleMessage?: (message: SocketEvent) => void;
  socketConnected?: () => void;
  socketDisconnected?: () => void;
};

// Capture every websocket the store constructs so tests can drive inbound
// events without a real socket.
const mockSockets: MockSocket[] = [];
jest.mock('../services/websocket-service', () => ({
  __esModule: true,
  default: jest.fn().mockImplementation(function fakeSocket(this: MockSocket, accessToken: string) {
    this.accessToken = accessToken;
    this.shutdown = jest.fn();
    mockSockets.push(this);
  }),
}));

const testConfig = { ...makeEmptyClientConfig(), name: 'test server', summary: 'from api' };
const onlineStatus = { ...makeEmptyServerStatus(), online: true, viewerCount: 3 };

type Services = {
  configService: { getConfig: jest.Mock };
  statusService: { getStatus: jest.Mock };
  chatService: { registerUser: jest.Mock; getChatHistory: jest.Mock };
};

const makeServices = (): Services => ({
  configService: { getConfig: jest.fn().mockResolvedValue(testConfig) },
  statusService: { getStatus: jest.fn().mockResolvedValue(onlineStatus) },
  chatService: {
    registerUser: jest.fn().mockResolvedValue({
      id: 'u1',
      accessToken: 'new-token',
      displayName: 'rando',
      displayColor: 2,
    }),
    getChatHistory: jest.fn().mockResolvedValue([]),
  },
});

const renderStore = (services: Services) => {
  const store = createStore();
  render(
    <Provider store={store}>
      <ClientConfigServiceContext.Provider value={services.configService}>
        <ChatServiceContext.Provider value={services.chatService}>
          <ServerStatusServiceContext.Provider value={services.statusService}>
            <ClientConfigStore />
          </ServerStatusServiceContext.Provider>
        </ChatServiceContext.Provider>
      </ClientConfigServiceContext.Provider>
    </Provider>,
  );
  return store;
};

const chatEvent = (id: string, body: string, timestamp = new Date()): SocketEvent =>
  ({
    type: MessageType.CHAT,
    id,
    timestamp,
    body,
    user: { id: 'u2', displayName: 'someone', displayColor: 1 },
  }) as unknown as SocketEvent;

describe('ClientConfigStore', () => {
  beforeEach(() => {
    localStorage.clear();
    mockSockets.length = 0;
    jest.spyOn(console, 'error').mockImplementation(() => {});
  });

  afterEach(() => {
    jest.restoreAllMocks();
  });

  it('fetches config and status from the API after mount and applies them', async () => {
    const services = makeServices();
    const store = renderStore(services);

    await waitFor(() => expect(store.get(isClientConfigLoadedAtom)).toBe(true));
    expect(services.configService.getConfig).toHaveBeenCalled();
    expect(store.get(clientConfigStateAtom).summary).toBe('from api');

    await waitFor(() => expect(store.get(serverStatusState).online).toBe(true));
    // The app state machine must leave "loading" and reflect the live stream.
    await waitFor(() => expect(store.get(appStateAtom).videoAvailable).toBe(true));
  });

  it('registers a new chat user and stores the access token', async () => {
    const services = makeServices();
    const store = renderStore(services);

    await waitFor(() => expect(store.get(accessTokenAtom)).toBe('new-token'));
    expect(services.chatService.registerUser).toHaveBeenCalled();
    expect(localStorage.getItem('accessToken')).toBe('new-token');
    expect(store.get(currentUserAtom).displayName).toBe('rando');
  });

  it('refreshes personalized page content after first-time registration when chat is disabled', async () => {
    // The first answer is for a visitor nobody knows. Plugins can show more to
    // somebody who has a token.
    const services = makeServices();
    const page = (extraPageContent: string) => ({
      ...testConfig,
      chatDisabled: true,
      extraPageContent,
    });
    services.configService.getConfig
      .mockResolvedValueOnce(page('<p>visitor</p>'))
      .mockResolvedValue(page('<p>registered viewer</p>'));
    const store = renderStore(services);

    await waitFor(() => {
      expect(store.get(clientConfigStateAtom).extraPageContent).toBe('<p>registered viewer</p>');
    });
    expect(services.chatService.registerUser).toHaveBeenCalledTimes(1);
    expect(services.configService.getConfig).toHaveBeenCalledTimes(2);
    expect(localStorage.getItem('accessToken')).toBe('new-token');
  });

  describe('for somebody with an account', () => {
    const renderFor = (services: Services, session: { chatAccessToken?: string } | null) => {
      const store = createStore();
      const page = (current: typeof session) => (
        <Provider store={store}>
          <ClientConfigServiceContext.Provider value={services.configService}>
            <ChatServiceContext.Provider value={services.chatService}>
              <ServerStatusServiceContext.Provider value={services.statusService}>
                <ClientConfigStore session={current} />
              </ServerStatusServiceContext.Provider>
            </ChatServiceContext.Provider>
          </ClientConfigServiceContext.Provider>
        </Provider>
      );
      const view = render(page(session));
      return { store, unmount: view.unmount, become: next => view.rerender(page(next)) };
    };

    it('waits until it is known who that is, and makes no guest', async () => {
      const services = makeServices();
      const { store, become } = renderFor(services, null);
      await waitFor(() => expect(store.get(isClientConfigLoadedAtom)).toBe(true));
      expect(mockSockets).toHaveLength(0);

      become({ chatAccessToken: 'account-token' });
      await waitFor(() => expect(mockSockets).toHaveLength(1));
      expect(mockSockets[0].accessToken).toBe('account-token');
      expect(services.chatService.registerUser).not.toHaveBeenCalled();
      expect(localStorage.getItem('accessToken')).toBeNull();
    });

    it('goes on as a guest after signing out', async () => {
      const services = makeServices();
      const { become } = renderFor(services, { chatAccessToken: 'account-token' });
      await waitFor(() => expect(mockSockets).toHaveLength(1));

      become({});
      await waitFor(() => expect(mockSockets).toHaveLength(2));
      expect(mockSockets[0].shutdown).toHaveBeenCalled();
      expect(mockSockets[1].accessToken).toBe('new-token');
    });

    it('leaves nothing behind for the next page', async () => {
      const services = makeServices();
      const { store, unmount } = renderFor(services, { chatAccessToken: 'account-token' });
      await waitFor(() => expect(mockSockets).toHaveLength(1));
      act(() => mockSockets[0].handleMessage?.(chatEvent('m1', 'hello')));
      expect(store.get(chatMessagesAtom)).toHaveLength(1);

      unmount();
      expect(mockSockets[0].shutdown).toHaveBeenCalled();
      expect(store.get(websocketServiceAtom)).toBeNull();
      expect(store.get(chatMessagesAtom)).toHaveLength(0);
      expect(store.get(clientConfigStateAtom)).toEqual(makeEmptyClientConfig());
    });
  });

  it('reuses a saved access token instead of re-registering', async () => {
    localStorage.setItem('accessToken', 'saved-token');
    const services = makeServices();
    const store = renderStore(services);

    await waitFor(() => expect(store.get(accessTokenAtom)).toBe('saved-token'));
    expect(services.chatService.registerUser).not.toHaveBeenCalled();
  });

  it('starts the websocket with the access token once config is loaded', async () => {
    const services = makeServices();
    const store = renderStore(services);

    await waitFor(() => expect(mockSockets).toHaveLength(1));
    const socket = mockSockets[0];
    expect(socket.accessToken).toBe('new-token');
    expect(store.get(websocketServiceAtom)).toBe(socket);
    expect(typeof socket.handleMessage).toBe('function');
  });

  it('appends incoming chat messages to chat state', async () => {
    const services = makeServices();
    const store = renderStore(services);
    await waitFor(() => expect(mockSockets).toHaveLength(1));

    const message = chatEvent('msg-1', 'hello');
    act(() => mockSockets[0].handleMessage(message));

    expect(store.get(chatMessagesAtom)).toHaveLength(1);
    expect(store.get(chatMessagesAtom)[0]).toBe(message);
  });

  it('hides and re-shows messages on visibility updates', async () => {
    const services = makeServices();
    const store = renderStore(services);
    await waitFor(() => expect(mockSockets).toHaveLength(1));
    const socket = mockSockets[0];

    act(() => {
      socket.handleMessage(chatEvent('msg-1', 'one'));
      socket.handleMessage(chatEvent('msg-2', 'two'));
    });

    const visibility = (visible: boolean) =>
      ({
        type: MessageType.VISIBILITY_UPDATE,
        id: 'vis-1',
        timestamp: new Date(),
        visible,
        ids: ['msg-1'],
      }) as unknown as SocketEvent;

    act(() => socket.handleMessage(visibility(false)));
    expect(store.get(visibleChatMessagesSelector).map(m => m.id)).toEqual(['msg-2']);

    act(() => socket.handleMessage(visibility(true)));
    expect(store.get(visibleChatMessagesSelector).map(m => m.id)).toEqual(['msg-1', 'msg-2']);
  });

  it('keeps a timeout until it is over or ended, whatever this clock says', async () => {
    const store = renderStore(makeServices());
    await waitFor(() => expect(mockSockets).toHaveLength(1));

    // The server's clock is an hour ahead.
    const sent = Date.now() + 60 * 60 * 1000;
    const connectedInfo = (left?: number) =>
      act(() =>
        mockSockets[0].handleMessage({
          type: MessageType.CONNECTED_USER_INFO,
          id: 'info',
          timestamp: new Date(sent),
          user: { id: 'u1', displayName: 'rando' },
          timeoutUntil: left && new Date(sent + left).toISOString(),
        } as unknown as SocketEvent),
      );

    connectedInfo(60 * 1000);
    const left = store.get(chatTimeoutEndAtom) - Date.now();
    expect(left).toBeGreaterThan(55 * 1000);
    expect(left).toBeLessThanOrEqual(60 * 1000);

    connectedInfo();
    expect(store.get(chatTimeoutEndAtom)).toBeNull();

    connectedInfo(100);
    expect(store.get(chatTimeoutEndAtom)).not.toBeNull();
    await waitFor(() => expect(store.get(chatTimeoutEndAtom)).toBeNull());
  });

  it('ends a timeout that ran out while the computer slept', async () => {
    const store = renderStore(makeServices());
    await waitFor(() => expect(mockSockets).toHaveLength(1));
    const start = Date.now();
    const now = jest.spyOn(Date, 'now').mockReturnValue(start);
    act(() =>
      mockSockets[0].handleMessage({
        type: MessageType.CONNECTED_USER_INFO,
        id: 'info',
        timestamp: new Date(start),
        user: { id: 'u1', displayName: 'rando' },
        timeoutUntil: new Date(start + 10 * 60 * 1000).toISOString(),
      } as unknown as SocketEvent),
    );
    expect(store.get(chatTimeoutEndAtom)).not.toBeNull();

    // Timers stand still during sleep, the clock does not.
    now.mockReturnValue(start + 11 * 60 * 1000);
    act(() => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(store.get(chatTimeoutEndAtom)).toBeNull();
    now.mockRestore();
  });

  it('says why somebody got another name than they asked for', async () => {
    const services = makeServices();
    services.chatService.registerUser.mockResolvedValue({
      id: 'u1',
      accessToken: 'new-token',
      displayName: 'rando',
      displayColor: 2,
      message: 'The name <b> is not allowed in this chat, so you got another one.',
    });
    const store = renderStore(services);

    await waitFor(() => expect(store.get(chatMessagesAtom)).toHaveLength(1));
    expect(store.get(chatMessagesAtom)[0]).toMatchObject({
      type: MessageType.CHAT_ACTION,
      body: 'The name &lt;b&gt; is not allowed in this chat, so you got another one.',
    });
  });

  it('re-registers when the server rejects the saved token', async () => {
    localStorage.setItem('accessToken', 'stale-token');
    const services = makeServices();
    const store = renderStore(services);
    await waitFor(() => expect(mockSockets).toHaveLength(1));
    const socket = mockSockets[0];
    expect(socket.accessToken).toBe('stale-token');

    act(() =>
      socket.handleMessage({
        type: MessageType.ERROR_NEEDS_REGISTRATION,
        id: 'err-1',
        timestamp: new Date(),
      }),
    );

    expect(socket.shutdown).toHaveBeenCalled();
    await waitFor(() => expect(store.get(accessTokenAtom)).toBe('new-token'));
    expect(localStorage.getItem('accessToken')).toBe('new-token');
    expect(services.chatService.registerUser).toHaveBeenCalled();
    await waitFor(() => expect(mockSockets).toHaveLength(2));
    expect(mockSockets[1].accessToken).toBe('new-token');
  });

  it('surfaces a fatal error when the server is unreachable', async () => {
    const services = makeServices();
    services.configService.getConfig.mockRejectedValue(new Error('down'));
    services.statusService.getStatus.mockRejectedValue(new Error('down'));
    const store = renderStore(services);

    await waitFor(() => expect(store.get(fatalErrorStateAtom)).not.toBeNull());
    expect(store.get(fatalErrorStateAtom).title).toBe('Unable to reach the server');
  });

  it('recovers on the next poll after the first requests failed', async () => {
    jest.useFakeTimers();
    try {
      const services = makeServices();
      services.configService.getConfig.mockRejectedValueOnce(new Error('down'));
      services.statusService.getStatus.mockRejectedValueOnce(new Error('down'));
      services.chatService.registerUser.mockRejectedValueOnce(new Error('down'));
      const store = renderStore(services);

      await act(() => jest.advanceTimersByTimeAsync(0));
      expect(store.get(fatalErrorStateAtom)).not.toBeNull();
      expect(store.get(appStateAtom).videoAvailable).toBeFalsy();

      await act(() => jest.advanceTimersByTimeAsync(5000));
      expect(store.get(fatalErrorStateAtom)).toBeNull();
      expect(store.get(appStateAtom).videoAvailable).toBe(true);
      expect(store.get(clientConfigStateAtom).summary).toBe('from api');
      expect(store.get(accessTokenAtom)).toBe('new-token');
      expect(mockSockets).toHaveLength(1);

      // What went well is not asked for again.
      await act(() => jest.advanceTimersByTimeAsync(5000));
      expect(services.chatService.registerUser).toHaveBeenCalledTimes(2);
    } finally {
      jest.useRealTimers();
    }
  });

  it('keeps a limited number of messages, and waits while somebody reads further up', async () => {
    const store = renderStore(makeServices());
    await waitFor(() => expect(mockSockets).toHaveLength(1));
    const full = MESSAGE_LIMIT + MESSAGE_LIMIT_SLACK;
    const send = (id: number) => mockSockets[0].handleMessage(chatEvent(`msg-${id}`, 'hello'));

    act(() => {
      store.set(isReadingBackAtom, true);
      for (let id = 1; id <= full + 1; id += 1) send(id);
    });
    await act(() => new Promise(resolve => setTimeout(resolve, 600)));
    expect(store.get(chatMessagesAtom)).toHaveLength(full + 1);

    act(() => store.set(isReadingBackAtom, false));
    await waitFor(() => expect(store.get(chatMessagesAtom)).toHaveLength(MESSAGE_LIMIT));
    expect(store.get(chatMessagesAtom).at(-1).id).toBe(`msg-${full + 1}`);
  });

  describe('after a reconnect', () => {
    const start = Date.now() - 60 * 60 * 1000;
    const second = (value: number) => new Date(start + value * 1000);
    const history = (...seconds: number[]) =>
      seconds.map(value => chatEvent(`msg-${value}`, `${value}`, second(value)));
    const connected = {
      type: MessageType.CONNECTED_USER_INFO,
      id: 'info',
      timestamp: second(0),
      user: { id: 'u1', displayName: 'rando', displayColor: 2 },
    } as unknown as SocketEvent;
    const visibility = (id: string, visible: boolean) =>
      ({
        type: MessageType.VISIBILITY_UPDATE,
        id: 'vis',
        visible,
        ids: [id],
      }) as unknown as SocketEvent;

    // A chat with messages 1 to 3 on screen.
    const openChat = async () => {
      const services = makeServices();
      services.chatService.getChatHistory.mockResolvedValue(history(1, 2, 3));
      const store = renderStore(services);
      await waitFor(() => expect(mockSockets).toHaveLength(1));
      await waitFor(() => expect(store.get(chatMessagesAtom)).toHaveLength(3));
      const [socket] = mockSockets;
      act(() => socket.handleMessage(connected));
      expect(services.chatService.getChatHistory).toHaveBeenCalledTimes(1);

      // Answers are given by hand, to choose what happens before they arrive.
      const answers: ((messages: SocketEvent[]) => Promise<void>)[] = [];
      services.chatService.getChatHistory.mockImplementation(
        () =>
          new Promise(resolve => {
            answers.push(messages => act(async () => resolve(messages)));
          }),
      );
      const reconnect = () =>
        act(() => {
          socket.socketDisconnected();
          socket.handleMessage(connected);
        });
      const visible = () => store.get(visibleChatMessagesSelector).map(({ id }) => id);
      return { services, store, socket, answers, reconnect, visible };
    };

    it('adds what was missed, in order and once', async () => {
      const { socket, answers, reconnect, visible } = await openChat();
      reconnect();
      act(() => socket.handleMessage(chatEvent('msg-6', '6', second(6))));
      await answers[0](history(1, 2, 3, 4, 5));
      expect(visible()).toEqual(['msg-1', 'msg-2', 'msg-3', 'msg-4', 'msg-5', 'msg-6']);
    });

    it('hides what a moderator hid and shows what came back', async () => {
      const { socket, answers, reconnect, visible } = await openChat();
      act(() => socket.handleMessage(visibility('msg-1', false)));
      reconnect();
      await answers[0](history(1, 3));
      expect(visible()).toEqual(['msg-1', 'msg-3']);
    });

    it('trusts the socket over an answer that was already on its way', async () => {
      const { socket, answers, reconnect, visible } = await openChat();
      reconnect();
      act(() => socket.handleMessage(visibility('msg-2', false)));
      await answers[0](history(1, 2, 3));
      expect(visible()).toEqual(['msg-1', 'msg-3']);
    });

    it('ignores an answer that a newer connection has overtaken', async () => {
      const { answers, reconnect, visible } = await openChat();
      reconnect();
      reconnect();
      await answers[1](history(1, 3, 4));
      await answers[0]([]);
      expect(visible()).toEqual(['msg-1', 'msg-3', 'msg-4']);
    });

    it('keeps the chat when the history cannot be loaded, and asks again next time', async () => {
      const { services, socket, answers, reconnect, visible } = await openChat();
      services.chatService.getChatHistory.mockRejectedValueOnce(new Error('down'));
      reconnect();
      await act(async () => {});
      expect(visible()).toEqual(['msg-1', 'msg-2', 'msg-3']);

      act(() => socket.handleMessage(connected));
      await answers[0](history(1, 2, 3, 4));
      expect(visible()).toEqual(['msg-1', 'msg-2', 'msg-3', 'msg-4']);
    });

    it.each([
      ['an error', () => Promise.reject(new Error('busy'))],
      ['no list', () => Promise.resolve(null)],
    ])('asks again by itself after %s', async (_, answer) => {
      const { services, answers, reconnect, visible } = await openChat();
      jest.useFakeTimers();
      try {
        services.chatService.getChatHistory.mockImplementationOnce(answer);
        reconnect();
        await act(async () => {});
        expect(answers).toHaveLength(0);

        await act(async () => jest.advanceTimersByTime(4000));
        await answers[0](history(1, 2, 3, 4));
        expect(visible()).toEqual(['msg-1', 'msg-2', 'msg-3', 'msg-4']);
      } finally {
        jest.useRealTimers();
      }
    });

    it('respects the limit on messages', async () => {
      const { store, socket, answers, reconnect } = await openChat();
      act(() => {
        for (let id = 4; id <= MESSAGE_LIMIT + MESSAGE_LIMIT_SLACK; id += 1) {
          socket.handleMessage(chatEvent(`msg-${id}`, `${id}`, second(id)));
        }
      });
      reconnect();
      const last = MESSAGE_LIMIT + MESSAGE_LIMIT_SLACK;
      await answers[0](history(...Array.from({ length: 50 }, (_, index) => last - 40 + index)));
      await waitFor(() => expect(store.get(chatMessagesAtom)).toHaveLength(MESSAGE_LIMIT));
      expect(store.get(chatMessagesAtom).at(-1).id).toBe(`msg-${last + 9}`);
    });
  });
});
