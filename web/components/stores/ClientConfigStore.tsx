import { FC, useContext, useEffect, useRef } from 'react';
import { clientConfigStateAtom } from './clientConfigAtom';
import { atom, useAtom, useSetAtom, useStore } from 'jotai';
import { useMachine } from '@xstate/react';
import escapeHtml from 'lodash/escape';
import { makeEmptyClientConfig } from '../../interfaces/client-config.model';
import { ClientConfigServiceContext } from '../../services/client-config-service';
import { ChatServiceContext } from '../../services/chat-service';
import WebsocketService from '../../services/websocket-service';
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
import {
  chatInputDraftAtom,
  chatMessagesAtom,
  chatTimeoutEndAtom,
  clockSkewAtom,
  currentUserAtom,
  removedMessageIdsAtom,
  websocketServiceAtom,
} from './chatAtoms';
import { useChatLog } from './useChatLog';
import { DisplayableError } from '../../types/displayable-error';

export {
  chatInputDraftAtom,
  chatMessagesAtom,
  chatTimeoutEndAtom,
  clockSkewAtom,
  currentUserAtom,
  websocketServiceAtom,
};
export {
  isReadingBackAtom,
  MESSAGE_LIMIT,
  MESSAGE_LIMIT_SLACK,
  visibleChatMessagesSelector,
} from './chatAtoms';

const SERVER_STATUS_POLL_DURATION = 5000;

const ACCESS_TOKEN_KEY = 'accessToken';

const serverConnectivityError = `The stream server is not responding. Check your internet connection and that the server is running.`;

// Server status is what gets updated such as viewer count, durations,
// stream title, online/offline state, etc.
export const serverStatusState = atom<ServerStatus>(makeEmptyServerStatus());

// The config that comes from the API.
export { clientConfigStateAtom };

// Whether the client config has been fetched.
// Consumers that must not act on default config values (like the player,
// whose video.js options are init-only) gate on this.
export const isClientConfigLoadedAtom = atom<boolean>(false);

// The `null as T` casts below matter: this project compiles without
// strictNullChecks, so a bare null would match jotai's read-function
// overload and produce a read-only atom instead of a writable one.
export const accessTokenAtom = atom<string>(null as string);

export const chatAuthenticatedAtom = atom<boolean>(false);

// Starts in the "loading" app state to match the statically-exported HTML.
export const appStateAtom = atom<AppStateOptions>(makeEmptyAppState());

export const isMobileAtom = atom<boolean | undefined>(undefined as boolean | undefined);

export const isVideoPlayingAtom = atom<boolean>(false);

export const fatalErrorStateAtom = atom<DisplayableError>(null as DisplayableError);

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

export type ClientConfigStoreProps = {
  // The person who is signed in to the site and chats under that name. Null
  // while that is not known yet, and left out where nobody can be signed in.
  session?: { chatAccessToken?: string } | null;
};

export const ClientConfigStore: FC<ClientConfigStoreProps> = ({ session }) => {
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
  const [accessToken, setAccessToken] = useAtom(accessTokenAtom);
  const setAppState = useSetAtom(appStateAtom);
  const setGlobalFatalErrorMessage = useSetAtom(fatalErrorStateAtom);
  const setWebsocketService = useSetAtom(websocketServiceAtom);
  const [hasLoadedConfig, setHasLoadedConfig] = useAtom(isClientConfigLoadedAtom);
  const log = useChatLog(() => ChatService.getChatHistory(store.get(accessTokenAtom)));

  const ws = useRef<WebsocketService>(null);
  // False once the page is gone. Answers that come later belong to nobody.
  const isHere = useRef(false);
  const hasBeenModeratorNotified = useRef(false);
  // What has to be asked for again once the server answers.
  const failedRequests = useRef(new Map<'config' | 'registration', () => void>());
  // The chat token of the account that writes here. Undefined for a guest.
  const account = useRef<string>(undefined);
  // The one that the chat did not take.
  const refusedToken = useRef<string>(undefined);
  const isSessionKnown = session !== null;
  const accountToken = session?.chatAccessToken;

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
      if (!isHere.current) return;
      setClientConfig(config);
      setGlobalFatalErrorMessage(null);
      setHasLoadedConfig(true);
    } catch (error) {
      if (!isHere.current) return;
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
      if (!isHere.current) return;
      handleStatusChange(status);
      setServerStatus(status);

      const { serverTime } = status;

      const clockSkew = new Date(serverTime).getTime() - Date.now();
      setClockSkew(clockSkew);

      setGlobalFatalErrorMessage(null);
      retryFailedRequests();
    } catch (error) {
      if (!isHere.current) return;
      sendEvent([AppStateEvent.Fail]);
      setGlobalFatalError('Unable to reach the server', serverConnectivityError);
      console.error(`serverStatusState -> getStatus() ERROR: \n`, error);
    }
  };

  const registerGuest = async (optionalDisplayName?: string) => {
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
      setLocalStorage(ACCESS_TOKEN_KEY, newAccessToken);
      // Gone, or signed in to an account meanwhile.
      if (!isHere.current || account.current) return;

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
        log.add(answer);
      }
      setAccessToken(newAccessToken);
      await updateClientConfig();
    } catch (e) {
      if (!isHere.current) return;
      failedRequests.current.set('registration', () => registerGuest(optionalDisplayName));
      sendEvent([AppStateEvent.Fail]);
      console.error(`ChatService -> registerUser() ERROR: \n${e}`);
    }
  };

  const stopChat = () => {
    ws.current?.shutdown();
    ws.current = null;
    setWebsocketService(null);
  };

  const resetAndReAuth = () => {
    // The chat goes on as a guest when it does not know the account.
    if (account.current) {
      refusedToken.current = account.current;
      account.current = undefined;
    } else {
      setLocalStorage(ACCESS_TOKEN_KEY, '');
    }
    setAccessToken(null);
    stopChat();
    registerGuest();
  };

  const handleMessage = (message: SocketEvent) => {
    log.heard(message.id);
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
        log.connected();
        if (!hasBeenModeratorNotified.current && new ChatEvent(message).user?.isModerator) {
          log.add(message);
          hasBeenModeratorNotified.current = true;
        }
        break;
      case MessageType.NAME_CHANGE:
        handleNameChangeEvent(message as NameChangeEvent, setChatMessages, setCurrentUser);
        break;
      case MessageType.CHAT:
      case MessageType.USER_JOINED:
      case MessageType.USER_PARTED:
      case MessageType.SYSTEM:
      case MessageType.CHAT_ACTION:
      case MessageType.FEDIVERSE_ENGAGEMENT_FOLLOW:
      case MessageType.FEDIVERSE_ENGAGEMENT_LIKE:
      case MessageType.FEDIVERSE_ENGAGEMENT_REPOST:
        log.add(message);
        break;
      case MessageType.VISIBILITY_UPDATE: {
        const { ids, visible } = message as MessageVisibilityEvent;
        log.heard(...ids);
        log.setVisibility(ids, visible);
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
      stopChat();

      const { socketHostOverride } = clientConfig;

      // Get a copy of the browser location without #fragments.
      const location = window.location.origin + window.location.pathname;
      const host = socketHostOverride || location;

      const socket = new WebsocketService(accessToken, '/ws', host);
      socket.handleMessage = handleMessage;
      socket.socketDisconnected = log.disconnected;
      ws.current = socket;
      setWebsocketService(socket);
    } catch (error) {
      console.error(`ChatService -> startChat() ERROR: \n${error}`);
      sendEvent([AppStateEvent.ChatUserDisabled]);
    }
  };

  // Somebody can go on to another page of the site. Nothing of this chat, and
  // none of the owner's colors, may be left there.
  const forget = () => {
    stopChat();
    store.set(serverStatusState, makeEmptyServerStatus());
    store.set(clientConfigStateAtom, makeEmptyClientConfig());
    store.set(isClientConfigLoadedAtom, false);
    store.set(accessTokenAtom, null);
    store.set(currentUserAtom, null);
    store.set(chatAuthenticatedAtom, false);
    store.set(chatMessagesAtom, []);
    store.set(removedMessageIdsAtom, new Set<string>());
    store.set(chatTimeoutEndAtom, null);
    store.set(clockSkewAtom, 0);
    store.set(isVideoPlayingAtom, false);
    store.set(fatalErrorStateAtom, null);
    store.set(appStateAtom, makeEmptyAppState());
  };

  useEffect(() => {
    isHere.current = true;
    updateClientConfig();
    updateServerStatus();
    const poll = setInterval(updateServerStatus, SERVER_STATUS_POLL_DURATION);

    return () => {
      isHere.current = false;
      clearInterval(poll);
      forget();
    };
  }, []);

  // Who writes here: the account, or else a guest with a name of the server.
  useEffect(() => {
    if (!isSessionKnown) return;
    account.current = accountToken === refusedToken.current ? undefined : accountToken;
    if (account.current) {
      setAccessToken(account.current);
      return;
    }
    // If the URL includes a ?displayname=xyz query param, use it as the
    // proposed display name when registering a new chat user (the server may
    // sanitize or override it). It has no effect if the visitor has
    // previously registered (an access token is already saved).
    registerGuest(getDisplayNameFromQuery(window.location.search));
  }, [isSessionKnown, accountToken]);

  useEffect(() => {
    if (clientConfig.chatDisabled || !accessToken || !hasLoadedConfig) return;
    startChat();
  }, [hasLoadedConfig, accessToken]);

  // A timeout ends by itself: nothing arrives from the server then.
  useEffect(() => {
    if (!chatTimeoutEnd) return undefined;
    return watchTimeLeft(chatTimeoutEnd, left => {
      if (left === 0) setChatTimeoutEnd(null);
    });
  }, [chatTimeoutEnd]);

  useEffect(() => {
    if (accessToken) log.load();
  }, [accessToken]);

  useEffect(() => {
    const applySnapshot = state => {
      setAppState(metaForSnapshot(state));
    };
    const subscription = appStateService.subscribe(applySnapshot);
    // Sync the current snapshot too: the effects above run first and can
    // transition the machine before this subscription attaches. xstate v4's
    // onTransition also fired on every event, transition or not, which papered
    // over that ordering; v5's subscribe only fires on real transitions.
    applySnapshot(appStateService.getSnapshot());
    return () => subscription.unsubscribe();
  }, []);

  return null;
};
