import { Virtuoso } from 'react-virtuoso';
import { useState, useMemo, useRef, CSSProperties, FC, useEffect } from 'react';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { Interweave } from 'interweave';
import { useAtomValue, useSetAtom } from 'jotai';
import cn from 'classnames';
import { ArrowRightDoubleIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import {
  ConnectedClientInfoEvent,
  FediverseEvent,
  MessageType,
  NameChangeEvent,
} from '../../../interfaces/socket-events';
import styles from './ChatContainer.module.scss';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { ChatUserMessage } from '../ChatUserMessage/ChatUserMessage';
import { ChatTimeoutNotice } from '../ChatTimeoutNotice/ChatTimeoutNotice';
import { ChatTextField } from '../ChatTextField/ChatTextField';
import { ChatModeratorNotification } from '../ChatModeratorNotification/ChatModeratorNotification';
import { ChatSystemMessage } from '../ChatSystemMessage/ChatSystemMessage';
import { ChatEventMessage, ChatEventType } from '../ChatEventMessage/ChatEventMessage';
import { ScrollToBotBtn } from './ScrollToBotBtn';
import { ChatPlaceholder, ChatPlaceholderProps } from './ChatPlaceholder';
import { clampChatWidth, ResizeHandle } from './ResizeHandle';
import { useChatConnection } from './useChatConnection';
import { useStickToBottom } from './useStickToBottom';
import { useAuthorGround } from '../useAuthorGround';
import { ChatActionMessage } from '../ChatActionMessage/ChatActionMessage';
import { ChatSocialMessage } from '../ChatSocialMessage/ChatSocialMessage';
import { ChatNameChangeMessage } from '../ChatNameChangeMessage/ChatNameChangeMessage';
import { User } from '../../../interfaces/user.model';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import {
  appStateAtom,
  ChatState,
  chatStateAtom,
  chatTimeoutEndAtom,
  clientConfigStateAtom,
} from '../../stores/ClientConfigStore';
import { getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { Localization } from '../../../types/localization';

export type ChatContainerProps = {
  messages: ChatMessage[];
  usernameToHighlight: string;
  chatUserId: string;
  isModerator: boolean;
  showInput?: boolean;
  height?: string;
  chatAvailable: boolean;
  focusInput?: boolean;
  desktop?: boolean;
  readonly?: boolean;
  inputEnabled?: boolean;
  inputDisabledPlaceholder?: string;
};

const DEFAULT_CHAT_WIDTH = 340;
const CHAT_WIDTH_KEY = 'djl-chat-width';
const MAX_GROUP_GAP = 1000 * 120;
// A long run still repeats the name now and then.
const MAX_GROUP_SIZE = 8;
// More arriving at once than this is a backlog, and lands without motion.
const MAX_ANIMATED_BATCH = 3;
const ENTER_TIME = 400;
const NONE: ReadonlySet<string> = new Set();

function shouldCollapseMessages(message: ChatMessage, previous: ChatMessage): boolean {
  if (!message || !message.user) {
    return false;
  }

  if (previous.type !== MessageType.CHAT) {
    return false;
  }

  const {
    user: { id },
  } = message;
  if (id !== previous.user.id) {
    return false;
  }

  if (!previous.timestamp || !message.timestamp) {
    return false;
  }

  const lastTimestamp = new Date(previous.timestamp).getTime();
  const thisTimestamp = new Date(message.timestamp).getTime();
  if (thisTimestamp - lastTimestamp > MAX_GROUP_GAP) {
    return false;
  }

  return true;
}

function checkIsModerator(message: ChatMessage | ConnectedClientInfoEvent) {
  const { user } = message;

  const u = new User(user);
  return u.isModerator;
}

function getInitialWidth(): number {
  const saved = Number(getLocalStorage(CHAT_WIDTH_KEY));
  return clampChatWidth(saved || DEFAULT_CHAT_WIDTH);
}

export const ChatContainer: FC<ChatContainerProps> = ({
  messages,
  usernameToHighlight,
  chatUserId,
  isModerator,
  showInput = true,
  height = 'auto',
  chatAvailable,
  desktop,
  focusInput = true,
  readonly = false,
  inputEnabled,
  inputDisabledPlaceholder,
}) => {
  // If inputEnabled is explicitly set, use that; otherwise fall back to chatAvailable
  const { t } = useTranslation();
  const { chatDisabled } = useAtomValue(clientConfigStateAtom);
  const chatOpen = !chatDisabled && (inputEnabled ?? chatAvailable);
  const timeoutEnd = useAtomValue(chatTimeoutEndAtom);
  const { appLoading, chatLoading, chatAvailable: serverHasChat } = useAtomValue(appStateAtom);
  const setChatState = useSetAtom(chatStateAtom);
  const connection = useChatConnection();
  const [unread, setUnread] = useState(0);
  const [width, setWidth] = useState(() => (desktop ? getInitialWidth() : 0));

  const containerRef = useRef<HTMLDivElement>(null);
  const authorGround = useAuthorGround(containerRef);
  const { list, scrollerRef, following, isFollowing, followOutput, settle, jumpToLatest } =
    useStickToBottom();

  // What the latest change to the list added. Worked out while rendering, so
  // the rows it creates already know that they are new.
  const [arrivals, setArrivals] = useState({ messages, added: 0, fresh: NONE });
  if (arrivals.messages !== messages) {
    const hadMessages = arrivals.messages.length > 0;
    const added = Math.max(0, messages.length - arrivals.messages.length);
    const animates = hadMessages && isFollowing && added > 0 && added <= MAX_ANIMATED_BATCH;
    setArrivals({
      messages,
      added,
      fresh: animates ? new Set(messages.slice(-added).map(({ id }) => id)) : NONE,
    });
  }

  // A row that scrolls out of the list and back must not enter again.
  useEffect(() => {
    if (!arrivals.fresh.size) return undefined;
    const timer = setTimeout(
      () => setArrivals(current => ({ ...current, fresh: NONE })),
      ENTER_TIME,
    );
    return () => clearTimeout(timer);
  }, [arrivals.fresh]);

  useEffect(() => {
    const { added } = arrivals;
    if (!added) return;
    const isOwn = messages
      .slice(-added)
      .some(({ type, user }) => type === MessageType.CHAT && user?.id === chatUserId);
    if (following.current) return;
    if (isOwn && added <= MAX_ANIMATED_BATCH) {
      jumpToLatest();
    } else {
      setUnread(count => count + added);
    }
  }, [arrivals.messages]);

  useEffect(() => {
    if (isFollowing) setUnread(0);
  }, [isFollowing]);

  const collapsedIndexes = useMemo(() => {
    let run = 1;
    return messages.map((message, index) => {
      const collapse =
        index > 0 && run < MAX_GROUP_SIZE && shouldCollapseMessages(message, messages[index - 1]);
      run = collapse ? run + 1 : 1;
      return collapse;
    });
  }, [messages]);

  const getFediverseMessage = (message: FediverseEvent) => <ChatSocialMessage message={message} />;

  const getUserJoinedMessage = (message: ChatMessage) => {
    const {
      user: { displayName, displayColor },
    } = message;
    const isAuthorModerator = checkIsModerator(message);
    return (
      <ChatEventMessage
        type={ChatEventType.Join}
        displayName={displayName}
        userColor={displayColor}
        isAuthorModerator={isAuthorModerator}
      />
    );
  };

  const getUserPartMessage = (message: ChatMessage) => {
    const {
      user: { displayName, displayColor },
    } = message;
    const isAuthorModerator = checkIsModerator(message);
    return (
      <ChatEventMessage
        type={ChatEventType.Part}
        displayName={displayName}
        userColor={displayColor}
        isAuthorModerator={isAuthorModerator}
      />
    );
  };

  const getActionMessage = (message: ChatMessage) => {
    const { body } = message;
    return <ChatActionMessage body={body} />;
  };

  const getConnectedInfoMessage = (message: ConnectedClientInfoEvent) => {
    const modStatusUpdate = checkIsModerator(message);
    if (!modStatusUpdate) {
      // Important note: We can't return null or an element with zero width
      // or zero height. So to work around this we return a very small 1x1 div.
      const st: CSSProperties = { width: '1px', height: '1px' };
      return <div style={st} />;
    }

    // Alert the user that they are a moderator.
    return <ChatModeratorNotification />;
  };

  const getUserChatMessageView = (index: number, message: ChatMessage) => {
    const isAuthorModerator = checkIsModerator(message);

    return (
      <ChatUserMessage
        message={message}
        showModeratorMenu={isModerator} // Moderators have access to an additional menu
        highlightString={usernameToHighlight} // What to highlight in the message
        sentBySelf={message.user?.id === chatUserId} // The local user sent this message
        sameUserAsLast={collapsedIndexes[index]}
        sameUserAsNext={collapsedIndexes[index + 1]}
        isAuthorModerator={isAuthorModerator}
        isAuthorBot={message.user?.isBot}
        isAuthorAuthenticated={message.user?.authenticated}
        key={message.id}
      />
    );
  };
  const getViewForMessage = (
    index: number,
    message: ChatMessage | NameChangeEvent | ConnectedClientInfoEvent | FediverseEvent,
  ) => {
    switch (message.type) {
      case MessageType.CHAT:
        return getUserChatMessageView(index, message as ChatMessage);
      case MessageType.NAME_CHANGE:
        return <ChatNameChangeMessage message={message as NameChangeEvent} />;
      case MessageType.CONNECTED_USER_INFO:
        return getConnectedInfoMessage(message as ConnectedClientInfoEvent);
      case MessageType.USER_JOINED:
        return getUserJoinedMessage(message as ChatMessage);
      case MessageType.USER_PARTED:
        return getUserPartMessage(message as ChatMessage);
      case MessageType.CHAT_ACTION:
        return getActionMessage(message as ChatMessage);
      case MessageType.SYSTEM:
        return (
          <ChatSystemMessage
            message={message as ChatMessage}
            highlightString={usernameToHighlight} // What to highlight in the message
            key={message.id}
          />
        );
      case MessageType.FEDIVERSE_ENGAGEMENT_FOLLOW:
        return getFediverseMessage(message as FediverseEvent);
      case MessageType.FEDIVERSE_ENGAGEMENT_LIKE:
        return getFediverseMessage(message as FediverseEvent);
      case MessageType.FEDIVERSE_ENGAGEMENT_REPOST:
        return getFediverseMessage(message as FediverseEvent);

      default:
        return null;
    }
  };

  const renderRow = (index: number, message: ChatMessage) => (
    <div className={cn(styles.row, arrivals.fresh.has(message.id) && styles.entering)}>
      {getViewForMessage(index, message)}
    </div>
  );

  const hasMessages = messages.length > 0;
  const messageList = useMemo(
    () =>
      hasMessages && (
        <Virtuoso
          id="virtuoso"
          className={styles.virtuoso}
          ref={list}
          scrollerRef={scrollerRef}
          data={messages}
          itemContent={renderRow}
          initialTopMostItemIndex={{ index: 'LAST', align: 'end' }}
          followOutput={() => followOutput(arrivals.added)}
          totalListHeightChanged={settle}
          increaseViewportBy={200}
          alignToBottom
        />
      ),
    [messages, arrivals, usernameToHighlight, chatUserId, isModerator],
  );

  // Re-clamp the chat size whenever the window resizes
  useEffect(() => {
    if (!desktop) return undefined;
    const reclamp = () => setWidth(clampChatWidth);
    window.addEventListener('resize', reclamp);
    return () => window.removeEventListener('resize', reclamp);
  }, [desktop]);

  const resize = (next: number) => {
    setWidth(next);
    setLocalStorage(CHAT_WIDTH_KEY, String(next));
  };

  // This button goes away with the column, so the one that brings the chat back
  // takes the focus.
  const hideChat = () => {
    setChatState(ChatState.HIDDEN);
    setTimeout(() => document.getElementById('show-chat-button')?.focus());
  };

  // Retrieve, clean, and attach username to newest chat message to be read out by screenreader
  function getLastMessage() {
    const lastMessage = messages[messages.length - 1];
    if (typeof lastMessage?.body === 'undefined') {
      return '';
    }
    const message = lastMessage.body.replace(/(<([^>]+)>)/gi, '');
    return lastMessage.user
      ? t(Localization.Frontend.Chat.announceUser, { name: lastMessage.user.displayName, message })
      : t(Localization.Frontend.Chat.announceSystem, { message });
  }
  const lastMessage = getLastMessage();

  // Without messages, the placeholder already says that chat is connecting.
  const connectionNotice =
    hasMessages &&
    {
      reconnecting: Localization.Frontend.Chat.reconnecting,
      stalled: Localization.Frontend.Chat.connecting,
    }[connection];

  function getPlaceholderState(): ChatPlaceholderProps['state'] {
    if (chatDisabled) return 'disabled';
    if (connection === 'reconnecting') return 'connecting';
    if (!chatAvailable) {
      // The server has chat open, so only the connection to it is missing.
      return appLoading || chatLoading || serverHasChat ? 'connecting' : 'offline';
    }
    if (connection !== 'connected') return 'connecting';
    return readonly || !showInput ? 'emptyReadonly' : 'empty';
  }

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="ChatContainer"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <div
        ref={containerRef}
        aria-live="off"
        id="chat-container"
        className={cn(styles.chatContainer, readonly && 'readonly-chat')}
        style={{ ...authorGround, ...(desktop && { width: `${width}px` }) }}
      >
        {desktop && (
          <div className={styles.header}>
            <h2 className={styles.title}>{t(Localization.Frontend.Chat.title)}</h2>
            <button
              type="button"
              className={styles.hide}
              aria-label={t(Localization.Frontend.UserMenu.hideChat)}
              title={t(Localization.Frontend.UserMenu.hideChat)}
              onClick={hideChat}
            >
              <Icon icon={ArrowRightDoubleIcon} size={18} />
            </button>
          </div>
        )}
        <div
          className={styles.list}
          style={{ height }}
          role="log"
          // Rows come and go as the list is virtualized, so the newest message
          // is announced from the region below instead.
          aria-live="off"
          aria-label={t(Localization.Frontend.Chat.messagesLabel)}
        >
          {hasMessages ? messageList : <ChatPlaceholder state={getPlaceholderState()} />}
          {hasMessages && !isFollowing && <ScrollToBotBtn unread={unread} onClick={jumpToLatest} />}
        </div>
        {connectionNotice && (
          <div className={styles.connection}>
            <Loader size={20}>{t(connectionNotice)}</Loader>
          </div>
        )}
        {showInput && <ChatTimeoutNotice endsAt={chatOpen ? timeoutEnd : null} />}
        {showInput && (
          <ChatTextField
            enabled={chatOpen && !timeoutEnd}
            focusInput={focusInput}
            disabledPlaceholder={
              chatOpen && timeoutEnd
                ? t(Localization.Frontend.Chat.timeoutPlaceholder)
                : inputDisabledPlaceholder
            }
          />
        )}
        {desktop && (
          <ResizeHandle
            container={containerRef}
            width={width}
            defaultWidth={DEFAULT_CHAT_WIDTH}
            onResize={resize}
          />
        )}
      </div>
      <span className={styles.chatAccessibilityHidden} aria-live="polite">
        <Interweave content={lastMessage} />
      </span>
    </ErrorBoundary>
  );
};
