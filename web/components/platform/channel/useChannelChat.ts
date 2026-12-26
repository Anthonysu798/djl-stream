import { useCallback, useEffect, useRef, useState } from 'react';
import { useSetAtom } from 'jotai';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import {
  ChatRefusedEvent,
  ChatRoomEvent,
  MessageType,
  MessageVisibilityEvent,
  SocketEvent,
} from '../../../interfaces/socket-events';
import { ChatRules } from '../../../interfaces/platform';
import { ChatRole } from '../../../interfaces/user.model';
import { platformApi } from '../../../services/platform-api';
import WebsocketService from '../../../services/websocket-service';
import { chatInputDraftAtom, currentUserAtom, websocketServiceAtom } from '../../stores/chatAtoms';
import { useChatLog } from '../../stores/useChatLog';

export type ChatRoomState = Pick<ChatRoomEvent, 'canChat' | 'code' | 'role' | 'until' | 'rules'>;

export type ChannelChatState = {
  // Undefined until the chat has said what one may do.
  room: ChatRoomState | undefined;
  // Why the last message was not accepted.
  refusal: ChatRefusedEvent | undefined;
  // When the next message can be sent, on this device's clock.
  waitUntil: number | null;
  // The message that was not accepted, for the field.
  returned: { html: string } | undefined;
  onSend: (html: string) => void;
  onEdit: () => void;
};

const NO_RULES: ChatRules = {
  protection: 'off',
  slowModeSeconds: 0,
  followersOnlyMinutes: -1,
  minAccountAgeMinutes: 0,
  minLevel: 0,
  allowLinks: true,
  rules: '',
};

// Whether it is the time that was wrong, and nothing about the message. Another
// one has to wait as well.
const isWait = (refusal: ChatRefusedEvent | undefined) =>
  refusal?.retryAfter > 0 && ['slow_mode', 'too_fast'].includes(refusal.code);

export type ChannelChatOptions = {
  handle: string;
  channelId: string;
  // Without one, a visitor only reads.
  accessToken: string | undefined;
  username: string | undefined;
  onSignedOut: () => void;
};

// Connects the store around it to the chat of a channel.
export const useChannelChat = ({
  handle,
  channelId,
  accessToken = '',
  username,
  onSignedOut,
}: ChannelChatOptions): ChannelChatState => {
  const setCurrentUser = useSetAtom(currentUserAtom);
  const setWebsocketService = useSetAtom(websocketServiceAtom);
  const setDraft = useSetAtom(chatInputDraftAtom);
  const [room, setRoom] = useState<ChatRoomState>();
  const [refusal, setRefusal] = useState<ChatRefusedEvent>();
  const [waitUntil, setWaitUntil] = useState<number | null>(null);
  const [returned, setReturned] = useState<{ html: string }>();
  // What was sent and not answered yet. The server answers in order.
  const sent = useRef<string[]>([]);
  const lastSent = useRef('');
  const refusedToken = useRef('');
  // What the socket has to know, which keeps the functions of the first render.
  const latest = useRef<{ rules?: ChatRules; role?: ChatRole; username?: string }>({ username });
  useEffect(() => {
    latest.current.username = username;
  }, [username]);

  // The name of an account is its own, so it tells who somebody is here.
  const meet = (messages: ChatMessage[]) => {
    const mine = messages.find(({ user }) => user && user.displayName === latest.current.username);
    if (mine) {
      const { id, displayName, displayColor } = mine.user;
      setCurrentUser(known =>
        known?.id === id ? known : { id, displayName, displayColor, isModerator: false },
      );
    }
  };

  const log = useChatLog(async () => {
    const history = await platformApi.getChannelChat(handle);
    if (Array.isArray(history)) meet(history);
    return history;
  });

  // The server does not know the token anymore. Asking once for each is enough: a
  // new one connects again.
  const renewToken = () => {
    if (!accessToken || refusedToken.current === accessToken) return;
    refusedToken.current = accessToken;
    onSignedOut();
  };

  const handleMessage = (message: SocketEvent, socket: WebsocketService) => {
    log.heard(message.id);
    switch (message.type) {
      case MessageType.CHAT_ROOM: {
        const { canChat, code, role, until, rules } = message as ChatRoomEvent;
        latest.current.rules = rules;
        latest.current.role = role;
        setRoom({ canChat, code, role, until, rules });
        // It comes first, once the connection receives messages.
        log.connected();
        if (code === 'signed_out') renewToken();
        break;
      }
      case MessageType.CHAT_REFUSED: {
        const refused = message as ChatRefusedEvent;
        const html = sent.current.shift() ?? lastSent.current;
        setRefusal(refused);
        if (isWait(refused)) setWaitUntil(Date.now() + refused.retryAfter * 1000);
        if (html) setReturned({ html });
        if (refused.code === 'signed_out') renewToken();
        break;
      }
      case MessageType.CHAT: {
        const chat = message as ChatMessage;
        log.add(chat);
        if (chat.user?.displayName !== latest.current.username) break;
        meet([chat]);
        sent.current.shift();
        setRefusal(undefined);
        const { role, rules } = latest.current;
        // The people who run the chat do not have to wait.
        if (!role && rules?.slowModeSeconds > 0) {
          setWaitUntil(Date.now() + rules.slowModeSeconds * 1000);
        }
        break;
      }
      case MessageType.USER_JOINED:
      case MessageType.USER_PARTED:
      case MessageType.SYSTEM:
      case MessageType.CHAT_ACTION:
        log.add(message);
        break;
      case MessageType.VISIBILITY_UPDATE: {
        const { ids, visible } = message as MessageVisibilityEvent;
        log.heard(...ids);
        log.setVisibility(ids, visible);
        break;
      }
      case MessageType.ERROR_USER_DISABLED:
        // The server hangs up after this, and would do so every time.
        socket.shutdown();
        setRoom({ canChat: false, code: 'suspended', rules: latest.current.rules ?? NO_RULES });
        break;
      default:
    }
  };

  useEffect(() => {
    sent.current = [];
    setRoom(undefined);
    setCurrentUser(null);
    setRefusal(undefined);
    setWaitUntil(null);
    const { origin, pathname } = window.location;
    const socket = new WebsocketService(accessToken, '/ws', origin + pathname, channelId);
    socket.handleMessage = message => handleMessage(message, socket);
    socket.socketDisconnected = () => {
      sent.current = [];
      log.disconnected();
    };
    setWebsocketService(socket);
    log.load();
    return () => {
      socket.shutdown();
      setWebsocketService(null);
    };
  }, [channelId, accessToken]);

  // A wait ends by itself, and with it what it was about.
  useEffect(() => {
    if (waitUntil === null) return undefined;
    const timer = setTimeout(
      () => {
        setWaitUntil(null);
        setRefusal(current => (isWait(current) ? undefined : current));
      },
      Math.max(0, waitUntil - Date.now()),
    );
    return () => clearTimeout(timer);
  }, [waitUntil]);

  const onSend = useCallback((html: string) => {
    sent.current.push(html);
    lastSent.current = html;
    setRefusal(undefined);
  }, []);

  // Whoever changes the text has read what was wrong with it.
  const onEdit = useCallback(
    () => setRefusal(current => (isWait(current) ? current : undefined)),
    [],
  );

  // Nothing that one account wrote may wait there for the next.
  const owner = useRef(username);
  useEffect(() => {
    if (owner.current && owner.current !== username) setDraft('');
    owner.current = username;
  }, [username]);

  return { room, refusal, waitUntil, returned, onSend, onEdit };
};
