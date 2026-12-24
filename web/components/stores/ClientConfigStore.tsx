import { FC, useContext, useEffect, useRef } from 'react';
import { atom, useAtom, useAtomValue, useSetAtom, useStore } from 'jotai';
import { useMachine } from '@xstate/react';
import escapeHtml from 'lodash/escape';
import { makeEmptyClientConfig, ClientConfig } from '../../interfaces/client-config.model';
import { ClientConfigServiceContext } from '../../services/client-config-service';
import { ChatServiceContext } from '../../services/chat-service';
import WebsocketService from '../../services/websocket-service';
import { ChatMessage } from '../../interfaces/chat-message.model';
import { CurrentUser } from '../../interfaces/current-user';
import { ServerStatus, makeEmptyServerStatus } from '../../interfaces/server-status.model';
import appStateModel, {
  AppStateEvent,
  AppStateOptions,
  makeEmptyAppState,
  metaForSnapshot,
} from './application-state';
import { watchTimeLeft } from '../../utils/chatTimeout';
import { setLocalStorage, getLocalStorage } from '../../utils/localStorage';
import { getDisplayNameFromQuery } from '../../utils/displayNameValidation';
import {
  ConnectedClientInfoEvent,
  MessageType,
  ChatEvent,
  NameChangeEvent,
  MessageVisibilityEvent,
  SocketEvent,
} from '../../interfaces/socket-events';
import { handleConnectedClientInfoMessage } from './eventhandlers/connected-client-info-handler';
import { ServerStatusServiceContext } from '../../services/status-service';
import { handleNameChangeEvent } from './eventhandlers/handleNameChangeEvent';
import { findHiddenMessages, mergeChatHistory } from './chatHistory';
import { DisplayableError } from '../../types/displayable-error';

const SERVER_STATUS_POLL_DURATION = 5000;

// Helper to safely parse hydration data injected into the page by the DJL Stream
// server (see ServerRenderedHydration). Read from a mount effect, never during
// render: the statically-exported HTML was built with empty config/status, so
// initializing state from this data during hydration makes React's first
// render differ from the server HTML (React errors #418/#423/#425).
// Returns both the config and whether parsing succeeded.
const getInitialConfig = (): { config: ClientConfig; success: boolean } => {
  if (typeof window !== 'undefined' && (window as any).configHydration) {
    try {
      const parsed = JSON.parse((window as any).configHydration);
      if (parsed) {
        return { config: parsed, success: true };
      }
    } catch (e) {
      console.error('Error parsing config hydration during init', e);
    }
  }
  return { config: makeEmptyClientConfig(), success: false };
};

const getInitialStatus = (): { status: ServerStatus; success: boolean } => {
  if (typeof window !== 'undefined' && (window as any).statusHydration) {
    try {
      const parsed = JSON.parse((window as any).statusHydration);
      if (parsed) {
        return { status: parsed, success: true };
      }
    } catch (e) {
      console.error('Error parsing status hydration during init', e);
    }
  }
  return { status: makeEmptyServerStatus(), success: false };
};

// How many messages the chat keeps, which is twenty times what a reload brings
// back. The oldest leave a hundred at a time.
export const MESSAGE_LIMIT = 1000;
export const MESSAGE_LIMIT_SLACK = 100;
const DROP_DELAY = 400;

const ACCESS_TOKEN_KEY = 'accessToken';

let serverStatusRefreshPoll: ReturnType<typeof setInterval>;
let hasBeenModeratorNotified = false;

const serverConnectivityError = `The stream server is not responding. Check your internet connection and that the server is running.`;

// Server status is what gets updated such as viewer count, durations,
// stream title, online/offline state, etc.
// Starts empty to match the statically-exported HTML; hydration data and API
// polls fill it in after mount.
export const serverStatusState = atom<ServerStatus>(makeEmptyServerStatus());

// The config that comes from the API.
// Starts empty to match the statically-exported HTML; hydration data or the
// API fills it in after mount.
export const clientConfigStateAtom = atom(makeEmptyClientConfig());

// Whether the client config has been populated, via hydration or the API.
// Consumers that must not act on default config values (like the player,
// whose video.js options are init-only) gate on this.
export const isClientConfigLoadedAtom = atom<boolean>(false);

// The `null as T` casts below matter: this project compiles without
// strictNullChecks, so a bare null would match jotai's read-function
// overload and produce a read-only atom instead of a writable one.
export const accessTokenAtom = atom<string>(null as string);

export const currentUserAtom = atom<CurrentUser>(null as CurrentUser);

export const chatMessagesAtom = atom<ChatMessage[]>([]);

export const chatAuthenticatedAtom = atom<boolean>(false);

// When this viewer can write in chat again, on this device's clock. Null unless
// a moderator has timed them out.
export const chatTimeoutEndAtom = atom<number | null>(null as number | null);

// Stores chat input draft to preserve text across mobile/desktop mode switches
export const chatInputDraftAtom = atom<string>('');

export const websocketServiceAtom = atom<WebsocketService>(null as WebsocketService);

// Starts in the "loading" app state to match the statically-exported HTML;
// the hydration mount effect in ClientConfigStore transitions it to
// online/offline immediately after mount.
export const appStateAtom = atom<AppStateOptions>(makeEmptyAppState());

export const isMobileAtom = atom<boolean | undefined>(undefined as boolean | undefined);

export const isVideoPlayingAtom = atom<boolean>(false);

export const fatalErrorStateAtom = atom<DisplayableError>(null as DisplayableError);

// How long to wait before asking for the chat history again after a failure.
const HISTORY_RETRY_DELAYS = [2000, 10_000];

export const clockSkewAtom = atom<Number>(0.0);

// Whether somebody has scrolled up in the chat. No message leaves meanwhile, so
// that nothing moves under them.
export const isReadingBackAtom = atom<boolean>(false);

const hasTooManyMessagesAtom = atom(
  get =>
    !get(isReadingBackAtom) && get(chatMessagesAtom).length > MESSAGE_LIMIT + MESSAGE_LIMIT_SLACK,
);

const removedMessageIdsAtom = atom<ReadonlySet<string>>(new Set<string>());

export const isChatAvailableSelector = atom(get => {
  const state: AppStateOptions = get(appStateAtom);
  const accessToken: string = get(accessTokenAtom);
  return Boolean(accessToken && state.chatAvailable);
});

// The requested state of chat in the UI
export enum ChatState {
  VISIBLE, // Chat is open (the default state when the stream is online)
  HIDDEN, // Chat is hidden
  POPPED_OUT, // Chat is playing in a popout window
  EMBEDDED, // This window is opened at /embed/chat/readwrite/
}

export const chatStateAtom = atom<ChatState>(
  (() => {
    // XXX Somehow, `window` is undefined here, even though this runs in client
    const window = globalThis;
    return window?.location?.pathname === '/embed/chat/readwrite/'
      ? ChatState.EMBEDDED
      : ChatState.VISIBLE;
  })(),
);

// We display in an "online/live" state as long as video is actively playing.
// Even during the time where technically the server has said it's no longer
// live, however the last few seconds of video playback is still taking place.
export const isOnlineSelector = atom(get => {
  const state: AppStateOptions = get(appStateAtom);
  const isVideoPlaying: boolean = get(isVideoPlayingAtom);
  return state.videoAvailable || isVideoPlaying;
});

export const visibleChatMessagesSelector = atom<ChatMessage[]>(get => {
  const messages: ChatMessage[] = get(chatMessagesAtom);
  const removedIds = get(removedMessageIdsAtom);
  return removedIds.size ? messages.filter(message => !removedIds.has(message.id)) : messages;
});

export const ClientConfigStore: FC = () => {
  const ClientConfigService = useContext(ClientConfigServiceContext);
  const ChatService = useContext(ChatServiceContext);
  const ServerStatusService = useContext(ServerStatusServiceContext);

  const store = useStore();
  const [, appStateSend, appStateService] = useMachine(appStateModel);
  const [currentUser, setCurrentUser] = useAtom(currentUserAtom);
  const setChatAuthenticated = useSetAtom(chatAuthenticatedAtom);
  const [clientConfig, setClientConfig] = useAtom(clientConfigStateAtom);
  const setServerStatus = useSetAtom(serverStatusState);
  const setClockSkew = useSetAtom(clockSkewAtom);
  const setChatMessages = useSetAtom(chatMessagesAtom);
  const [chatTimeoutEnd, setChatTimeoutEnd] = useAtom(chatTimeoutEndAtom);
  const hasTooManyMessages = useAtomValue(hasTooManyMessagesAtom);
  const [accessToken, setAccessToken] = useAtom(accessTokenAtom);
  const setAppState = useSetAtom(appStateAtom);
  const setGlobalFatalErrorMessage = useSetAtom(fatalErrorStateAtom);
  const setWebsocketService = useSetAtom(websocketServiceAtom);
  const setHiddenMessageIds = useSetAtom(removedMessageIdsAtom);
  const [hasLoadedConfig, setHasLoadedConfig] = useAtom(isClientConfigLoadedAtom);

  let ws: WebsocketService;

  // What has to be asked for again once the server answers.
  const failedRequests = useRef(new Map<'config' | 'registration', () => void>());
  // The latest request for the chat history, while it is under way. Messages
  // that the socket brings meanwhile are newer than the answer.
  const historyRequest = useRef<{ changedIds: Set<string> }>(null);
  const hasMissedMessages = useRef(false);
  const historyRetry = useRef<{ failures: number; timer?: ReturnType<typeof setTimeout> }>({
    failures: 0,
  });

  const setGlobalFatalError = (title: string, message: string) => {
    setGlobalFatalErrorMessage({
      title,
      message,
    });
  };
  const sendEvent = (events: string[]) => {
    // xstate v5 sends single event objects, so fan out the batch.
    events.forEach(event => appStateSend({ type: event }));
  };

  const handleStatusChange = (status: ServerStatus) => {
    const appState = appStateService.getSnapshot();
    if (appState.matches('loading') || appState.matches('serverFailure')) {
      const events = [AppStateEvent.Loaded];
      if (status.online) {
        events.push(AppStateEvent.Online);
      } else {
        events.push(AppStateEvent.Offline);
      }
      sendEvent(events);
      return;
    }

    if (status.online && appState.matches('ready')) {
      sendEvent([AppStateEvent.Online]);
    } else if (!status.online && !appState.matches({ ready: 'offline' })) {
      sendEvent([AppStateEvent.Offline]);
    }
  };

  const updateClientConfig = async () => {
    try {
      const config = await ClientConfigService.getConfig();
      setClientConfig(config);
      setGlobalFatalErrorMessage(null);
      setHasLoadedConfig(true);
    } catch (error) {
      failedRequests.current.set('config', updateClientConfig);
      setGlobalFatalError('Unable to reach the server', serverConnectivityError);
      console.error(`ClientConfigService -> getConfig() ERROR: \n`, error);
    }
  };

  const retryFailedRequests = () => {
    const retries = [...failedRequests.current.values()];
    failedRequests.current.clear();
    retries.forEach(retry => retry());
  };

  const updateServerStatus = async () => {
    try {
      const status = await ServerStatusService.getStatus();
      handleStatusChange(status);
      setServerStatus(status);

      const { serverTime } = status;

      const clockSkew = new Date(serverTime).getTime() - Date.now();
      setClockSkew(clockSkew);

      setGlobalFatalErrorMessage(null);
      retryFailedRequests();
    } catch (error) {
      sendEvent([AppStateEvent.Fail]);
      setGlobalFatalError('Unable to reach the server', serverConnectivityError);
      console.error(`serverStatusState -> getStatus() ERROR: \n`, error);
    }
  };

  const handleUserRegistration = async (optionalDisplayName?: string) => {
    const savedAccessToken = getLocalStorage(ACCESS_TOKEN_KEY);
    if (savedAccessToken) {
      setAccessToken(savedAccessToken);

      return;
    }

    try {
      sendEvent([AppStateEvent.NeedsRegister]);
      const response = await ChatService.registerUser(optionalDisplayName);
      const {
        accessToken: newAccessToken,
        displayName: newDisplayName,
        displayColor,
        message,
      } = response;
      if (!newAccessToken) {
        return;
      }

      setCurrentUser({
        ...currentUser,
        displayName: newDisplayName,
        displayColor,
      });
      if (message) {
        // Shown like the server's other answers to one person.
        const answer = {
          id: `registration-${response.id}`,
          type: MessageType.CHAT_ACTION,
          timestamp: new Date(Date.now() + Number(store.get(clockSkewAtom))),
          body: escapeHtml(message),
        } as ChatEvent;
        setChatMessages(currentState => [...currentState, answer]);
      }
      setAccessToken(newAccessToken);
      setLocalStorage(ACCESS_TOKEN_KEY, newAccessToken);
      await updateClientConfig();
    } catch (e) {
      failedRequests.current.set('registration', () => handleUserRegistration(optionalDisplayName));
      sendEvent([AppStateEvent.Fail]);
      console.error(`ChatService -> registerUser() ERROR: \n${e}`);
    }
  };

  const resetAndReAuth = () => {
    setLocalStorage(ACCESS_TOKEN_KEY, '');
    setAccessToken(null);
    ws?.shutdown();
    setWebsocketService(null);
    ws = null;
    handleUserRegistration();
  };

  const setMessageVisibility = (ids: string[], visible: boolean) => {
    if (!ids.length) return;
    setHiddenMessageIds(currentState => {
      const hiddenIds = new Set(currentState);
      ids.forEach(id => (visible ? hiddenIds.delete(id) : hiddenIds.add(id)));
      return hiddenIds;
    });
  };

  // Loads the history into the chat. It also shows what happened to the
  // messages that are already there while the connection was gone.
  const getChatHistory = async () => {
    const request = { changedIds: new Set<string>() };
    historyRequest.current = request;
    hasMissedMessages.current = false;
    clearTimeout(historyRetry.current.timer);
    try {
      const history = await ChatService.getChatHistory(store.get(accessTokenAtom));
      // A later connection has asked again.
      if (historyRequest.current !== request) return;
      // The server answers null when it could not read the history.
      if (!Array.isArray(history)) throw new Error('no history');
      historyRequest.current = null;
      historyRetry.current.failures = 0;

      const isUnchanged = (id: string) => !request.changedIds.has(id);
      const visibleIds = new Set(history.map(({ id }) => id));
      const hidden = findHiddenMessages(
        store.get(visibleChatMessagesSelector),
        history,
        Date.now() + Number(store.get(clockSkewAtom)),
      );
      const shownAgain = [...store.get(removedMessageIdsAtom)].filter(id => visibleIds.has(id));
      setMessageVisibility(hidden.filter(isUnchanged), false);
      setMessageVisibility(shownAgain.filter(isUnchanged), true);
      setChatMessages(currentState => mergeChatHistory(currentState, history));
    } catch (error) {
      // Tries again shortly, and at the next connection. Not everyone at once,
      // since a server that just came back has many viewers asking.
      if (historyRequest.current === request) {
        historyRequest.current = null;
        hasMissedMessages.current = true;
        const delay = HISTORY_RETRY_DELAYS[historyRetry.current.failures];
        historyRetry.current.failures += 1;
        if (delay) {
          historyRetry.current.timer = setTimeout(getChatHistory, delay * (1 + Math.random()));
        }
      }
      console.error(`ChatService -> getChatHistory() ERROR: \n${error}`);
    }
  };

  const handleMessage = (message: SocketEvent) => {
    historyRequest.current?.changedIds.add(message.id);
    switch (message.type) {
      case MessageType.ERROR_NEEDS_REGISTRATION:
        resetAndReAuth();
        break;
      case MessageType.CONNECTED_USER_INFO:
        handleConnectedClientInfoMessage(
          message as ConnectedClientInfoEvent,
          setChatAuthenticated,
          setCurrentUser,
          setChatTimeoutEnd,
        );
        // The server sends this first, once the connection receives messages.
        if (hasMissedMessages.current) getChatHistory();
        if (message as ChatEvent) {
          const m = new ChatEvent(message);
          if (!hasBeenModeratorNotified && m.user?.isModerator) {
            setChatMessages(currentState => [...currentState, message as ChatEvent]);
            hasBeenModeratorNotified = true;
          }
        }

        break;
      case MessageType.CHAT:
        setChatMessages(currentState => [...currentState, message as ChatEvent]);
        break;
      case MessageType.NAME_CHANGE:
        handleNameChangeEvent(message as NameChangeEvent, setChatMessages, setCurrentUser);
        break;
      case MessageType.USER_JOINED:
        setChatMessages(currentState => [...currentState, message as ChatEvent]);
        break;
      case MessageType.USER_PARTED:
        setChatMessages(currentState => [...currentState, message as ChatEvent]);
        break;
      case MessageType.SYSTEM:
        setChatMessages(currentState => [...currentState, message as ChatEvent]);
        break;
      case MessageType.CHAT_ACTION:
        setChatMessages(currentState => [...currentState, message as ChatEvent]);
        break;
      case MessageType.FEDIVERSE_ENGAGEMENT_FOLLOW:
        setChatMessages(currentState => [...currentState, message as unknown as ChatMessage]);
        break;
      case MessageType.FEDIVERSE_ENGAGEMENT_LIKE:
        setChatMessages(currentState => [...currentState, message as unknown as ChatMessage]);
        break;
      case MessageType.FEDIVERSE_ENGAGEMENT_REPOST:
        setChatMessages(currentState => [...currentState, message as unknown as ChatMessage]);
        break;
      case MessageType.VISIBILITY_UPDATE: {
        const { ids, visible } = message as MessageVisibilityEvent;
        ids.forEach(id => historyRequest.current?.changedIds.add(id));
        setMessageVisibility(ids, visible);
        break;
      }
      case MessageType.ERROR_USER_DISABLED:
        console.log('User has been disabled');
        sendEvent([AppStateEvent.ChatUserDisabled]);
        break;
      default:
        console.error('Unknown socket message type: ', message.type);
    }
  };

  const startChat = async () => {
    try {
      if (ws) {
        ws?.shutdown();
        setWebsocketService(null);
        ws = null;
      }

      const { socketHostOverride } = clientConfig;

      // Get a copy of the browser location without #fragments.
      const location = window.location.origin + window.location.pathname;
      const host = socketHostOverride || location;

      ws = new WebsocketService(accessToken, '/ws', host);
      ws.handleMessage = handleMessage;
      ws.socketDisconnected = () => {
        hasMissedMessages.current = true;
      };
      setWebsocketService(ws);
    } catch (error) {
      console.error(`ChatService -> startChat() ERROR: \n${error}`);
      sendEvent([AppStateEvent.ChatUserDisabled]);
    }
  };

  // Apply the server-injected hydration data (window.configHydration /
  // window.statusHydration) after mount. This fills in real config and
  // status without waiting on an API round trip, while keeping React's
  // hydration pass identical to the statically-exported HTML.
  useEffect(() => {
    const { config, success: hasHydratedConfig } = getInitialConfig();
    const { status, success: hasHydratedStatus } = getInitialStatus();

    if (hasHydratedConfig) {
      setClientConfig(config);
      setHasLoadedConfig(true);
    } else {
      updateClientConfig();
    }

    // If the URL includes a ?displayname=xyz query param, use it as the
    // proposed display name when registering a new chat user (the server may
    // sanitize or override it). It has no effect if the visitor has
    // previously registered (an access token is already saved).
    handleUserRegistration(getDisplayNameFromQuery(window.location.search));

    if (hasHydratedStatus) {
      handleStatusChange(status);
      setServerStatus(status);
      if (status.serverTime) {
        const clockSkew = new Date(status.serverTime).getTime() - Date.now();
        setClockSkew(clockSkew);
      }
    } else {
      updateServerStatus();
    }

    clearInterval(serverStatusRefreshPoll);
    serverStatusRefreshPoll = setInterval(() => {
      updateServerStatus();
    }, SERVER_STATUS_POLL_DURATION);

    return () => {
      clearInterval(serverStatusRefreshPoll);
    };
  }, []);

  useEffect(() => {
    if (clientConfig.chatDisabled) {
      return;
    }

    if (!accessToken) {
      return;
    }

    if (!hasLoadedConfig) {
      return;
    }

    if (ws) {
      return;
    }

    startChat();
  }, [hasLoadedConfig, accessToken]);

  // A timeout ends by itself: nothing arrives from the server then.
  useEffect(() => {
    if (!chatTimeoutEnd) return undefined;
    return watchTimeLeft(chatTimeoutEnd, left => {
      if (left === 0) setChatTimeoutEnd(null);
    });
  }, [chatTimeoutEnd]);

  useEffect(() => () => clearTimeout(historyRetry.current.timer), []);

  useEffect(() => {
    if (accessToken) {
      getChatHistory();
    }
  }, [accessToken]);

  // A moment after the arrival that made it too many, so that the list does not
  // have to scroll to a new row and drop old ones in one step.
  useEffect(() => {
    if (!hasTooManyMessages) return undefined;
    const timer = setTimeout(
      () => setChatMessages(currentState => currentState.slice(-MESSAGE_LIMIT)),
      DROP_DELAY,
    );
    return () => clearTimeout(timer);
  }, [hasTooManyMessages]);

  useEffect(() => {
    const applySnapshot = state => {
      setAppState(metaForSnapshot(state));
    };
    const subscription = appStateService.subscribe(applySnapshot);
    // Sync the current snapshot too: the hydration effect above runs first
    // and can transition the machine (e.g. straight to online) before this
    // subscription attaches. xstate v4's onTransition also fired on every
    // event, transition or not, which papered over that ordering; v5's
    // subscribe only fires on real transitions.
    applySnapshot(appStateService.getSnapshot());
    return () => subscription.unsubscribe();
  }, []);

  return null;
};
