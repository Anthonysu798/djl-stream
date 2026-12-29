import { Virtuoso } from 'react-virtuoso';
import {
  ComponentType,
  FC,
  ReactNode,
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useAtomValue, useSetAtom } from 'jotai';
import cn from 'classnames';
import { useTranslation } from '../../../utils/useTranslation';
import { MessageType } from '../../../interfaces/socket-events';
import styles from './ChatContainer.module.scss';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import type { MessageMenuProps } from '../ChatUserMessage/ChatUserMessage';
import { MenuStopContext } from '../ChatModerationActionMenu/MessageMenuButton';
import { ChatTimeoutNotice } from '../ChatTimeoutNotice/ChatTimeoutNotice';
import { ChatTextField, ChatTextFieldProps } from '../ChatTextField/ChatTextField';
import { ChatRow } from './ChatRow';
import { isByModerator } from './isByModerator';
import { ScrollToBotBtn } from './ScrollToBotBtn';
import { ChatHeader } from './ChatHeader';
import { ChatPlaceholder, ChatPlaceholderProps } from './ChatPlaceholder';
import { clampChatWidth, ResizeHandle } from './ResizeHandle';
import { countRuns } from './messageRuns';
import { useChatConnection } from './useChatConnection';
import { useStickToBottom } from './useStickToBottom';
import { useAnnouncer } from './useAnnouncer';
import { latestMention, wasHidden } from './concernsReader';
import { useAuthorGround } from '../useAuthorGround';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Loader } from '../../ui/Loader/Loader';
import {
  appStateAtom,
  ChatState,
  chatStateAtom,
  chatTimeoutEndAtom,
  clientConfigStateAtom,
  isReadingBackAtom,
  websocketServiceAtom,
} from '../../stores/ClientConfigStore';
import { getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { messageText } from '../../../utils/messageText';
import { openLinksInNewTab } from '../../../utils/openLinksInNewTab';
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
  // What the chat of a channel adds: its rules above the field, more about the
  // field, something else instead of it, its own moderation and its own way to
  // put the chat away.
  notice?: ReactNode;
  field?: Partial<ChatTextFieldProps>;
  insteadOfField?: ReactNode;
  messageMenu?: ComponentType<MessageMenuProps>;
  // Whether people who don't moderate have that menu as well, to report a message.
  canReport?: boolean;
  onHide?: () => void;
  // Something about the reader that only the chat of a channel knows. A new one
  // is read out.
  announcement?: { text: string };
};

const DEFAULT_CHAT_WIDTH = 340;
const CHAT_WIDTH_KEY = 'djl-chat-width';
// More arriving at once than this is a backlog, and lands without motion.
const MAX_ANIMATED_BATCH = 3;
const ENTER_TIME = 400;
// The server answers something that the reader sent within this time.
const ANSWER_TIME = 5000;
const NONE: ReadonlySet<string> = new Set();
// Room under the last message, which scrolls with the list.
const LIST_PARTS = { Footer: () => <div className={styles.end} /> };

// As wide as somebody made it, if the window has room for that.
function getWidth(): number {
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
  notice,
  field,
  insteadOfField,
  messageMenu,
  canReport = false,
  onHide,
  announcement,
}) => {
  // If inputEnabled is explicitly set, use that; otherwise fall back to chatAvailable
  const { t } = useTranslation();
  const { chatDisabled } = useAtomValue(clientConfigStateAtom);
  const chatOpen = !chatDisabled && (inputEnabled ?? chatAvailable);
  const timeoutEnd = useAtomValue(chatTimeoutEndAtom);
  const { appLoading, chatLoading, chatAvailable: serverHasChat } = useAtomValue(appStateAtom);
  const setChatState = useSetAtom(chatStateAtom);
  const setIsReadingBack = useSetAtom(isReadingBackAtom);
  const connection = useChatConnection();
  const [unread, setUnread] = useState(0);
  const [width, setWidth] = useState(getWidth);

  const containerRef = useRef<HTMLDivElement>(null);
  const authorGround = useAuthorGround(containerRef);
  const {
    list,
    scrollerRef,
    following,
    isFollowing,
    isHeld,
    followOutput,
    settle,
    holdAtBottom,
    jumpToLatest,
    hold,
  } = useStickToBottom();

  // What the latest change to the list added. Worked out while rendering, so
  // the rows it creates already know that they are new.
  const [arrivals, setArrivals] = useState(() => ({
    messages,
    added: [] as ChatMessage[],
    fresh: NONE,
    freshUntil: 0,
    runs: countRuns(messages),
    shrank: false,
  }));
  if (arrivals.messages !== messages) {
    // By id: one change can hide some messages and add others, in any place.
    const known = new Set(arrivals.messages.map(({ id }) => id));
    const added = messages.filter(({ id }) => !known.has(id));
    const animates =
      known.size > 0 && isFollowing && added.length > 0 && added.length <= MAX_ANIMATED_BATCH;
    setArrivals({
      messages,
      added,
      fresh: animates ? new Set(added.map(({ id }) => id)) : NONE,
      freshUntil: Date.now() + ENTER_TIME,
      runs: countRuns(messages, arrivals),
      shrank: messages.length < arrivals.messages.length,
    });
  }

  useEffect(() => {
    const { added } = arrivals;
    if (!added.length || following.current) return;
    const isOwn = added.some(
      ({ type, user }) => type === MessageType.CHAT && user?.id === chatUserId,
    );
    if (isOwn && added.length <= MAX_ANIMATED_BATCH) {
      jumpToLatest();
    } else {
      setUnread(count => count + added.length);
    }
  }, [arrivals.messages]);

  useLayoutEffect(() => {
    if (arrivals.shrank) holdAtBottom();
  }, [arrivals.messages]);

  useEffect(() => {
    if (isFollowing) setUnread(0);
    setIsReadingBack(!isFollowing);
    return () => setIsReadingBack(false);
  }, [isFollowing]);

  const renderRow = (index: number, message: ChatMessage) => (
    <ChatRow
      message={message}
      usernameToHighlight={usernameToHighlight}
      chatUserId={chatUserId}
      isModerator={isModerator}
      canReport={canReport}
      messageMenu={messageMenu}
      sameUserAsLast={arrivals.runs[index] > 1}
      sameUserAsNext={arrivals.runs[index + 1] > 1}
      freshUntil={arrivals.fresh.has(message.id) ? arrivals.freshUntil : 0}
      onHold={hold}
    />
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
          // Without it a row belongs to a place in the list. When a message above it
          // is hidden, an open dialog would be about whoever moves up to that place.
          computeItemKey={(_index, message) => message.id}
          components={LIST_PARTS}
          // The keyboard stops here to scroll.
          role="group"
          aria-label={t(Localization.Frontend.Chat.messagesLabel)}
          itemContent={renderRow}
          initialTopMostItemIndex={{ index: 'LAST', align: 'end' }}
          followOutput={() => followOutput(arrivals.added.length)}
          totalListHeightChanged={settle}
          increaseViewportBy={200}
          alignToBottom
        />
      ),
    [messages, arrivals, usernameToHighlight, chatUserId, isModerator, messageMenu, canReport, t],
  );

  // The Tab key only stops at the menu of the latest message, or it would be a long
  // way from the top of the chat to its field. From there it goes to all the others,
  // and also when somebody has scrolled up to read.
  const [isAtMenu, setIsAtMenu] = useState(false);
  const latestWithMenu =
    isModerator || canReport
      ? messages.findLast(
          ({ type, user }) => type === MessageType.CHAT && (isModerator || user?.id !== chatUserId),
        )
      : undefined;
  const isReadingBack = !isFollowing && !isHeld;
  const menuStop = isAtMenu || isReadingBack ? null : (latestWithMenu?.id ?? null);

  useEffect(() => {
    if (!desktop) return undefined;
    const fit = () => setWidth(getWidth());
    window.addEventListener('resize', fit);
    return () => window.removeEventListener('resize', fit);
  }, [desktop]);

  const resize = useCallback((next: number) => {
    setWidth(next);
    setLocalStorage(CHAT_WIDTH_KEY, String(next));
  }, []);

  // The button goes away with the column, so the one that brings the chat back
  // takes the focus.
  const hideChat = useCallback(() => {
    if (onHide) {
      onHide();
      return;
    }
    setChatState(ChatState.HIDDEN);
    setTimeout(() => document.getElementById('show-chat-button')?.focus());
  }, [onHide]);

  const { spoken, announce, announceMention } = useAnnouncer();
  const socket = useAtomValue(websocketServiceAtom);
  const heard = useRef(messages);
  // Somebody whose focus is on the list itself is there to read.
  const isListening = useRef(false);

  // What a screen reader hears of the chat is only what concerns the reader, and
  // while they are at the list the latest of what the others write. All the rest is
  // in the list.
  useEffect(() => {
    const before = heard.current;
    heard.current = messages;
    const { added } = arrivals;
    // Moderators are told about what they do themselves.
    if (!isModerator && wasHidden(before, messages, chatUserId)) {
      announce(t(Localization.Frontend.Moderation.messageHidden));
    }
    // What was there before the reader came is history.
    if (!before.length && added.length > 1) return;
    added.forEach(message => {
      const isAnswer =
        message.type === MessageType.CHAT_ACTION && Date.now() - socket?.lastSentAt < ANSWER_TIME;
      if (isAnswer) announce(messageText(message.body));
      if (message.type === MessageType.CONNECTED_USER_INFO && isByModerator(message)) {
        announce(t(Localization.Frontend.Chat.moderatorNotification));
      }
    });
    const mention =
      latestMention(added, { id: chatUserId, name: usernameToHighlight }) ??
      (isListening.current &&
        added.findLast(({ type, user }) => type === MessageType.CHAT && user?.id !== chatUserId));
    if (mention) {
      const message = messageText(mention.body);
      announceMention(
        mention.user
          ? t(Localization.Frontend.Chat.announceUser, { name: mention.user.displayName, message })
          : t(Localization.Frontend.Chat.announceSystem, { message }),
      );
    }
  }, [arrivals.messages]);

  useEffect(() => {
    if (announcement) announce(announcement.text);
  }, [announcement]);

  // Whether the reader may still write in the chat of the server, once they could.
  // A channel has more to say about it, in its announcements.
  const writing = useRef<'never' | 'open' | 'closed'>('never');
  useEffect(() => {
    if (field || readonly || !showInput) return;
    if (chatOpen) {
      if (writing.current === 'closed') announce(t(Localization.Frontend.Chat.timeoutOver));
      writing.current = 'open';
    } else if (writing.current === 'open') {
      announce(inputDisabledPlaceholder || t(Localization.Frontend.chatDisabled));
      writing.current = 'closed';
    }
  }, [chatOpen]);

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
        {desktop && <ChatHeader onHide={hideChat} />}
        <div
          className={styles.list}
          style={{ height }}
          role="log"
          // Rows come and go as the list is virtualized, and there are far too
          // many to read out. The region below says what concerns the reader.
          aria-live="off"
          aria-label={t(Localization.Frontend.Chat.messagesLabel)}
          onClickCapture={openLinksInNewTab}
          onFocus={({ target }) => {
            isListening.current = target.hasAttribute('data-virtuoso-scroller');
            if (target.matches('[aria-haspopup="menu"]')) setIsAtMenu(true);
          }}
          onBlur={({ currentTarget, relatedTarget }) => {
            isListening.current = false;
            if (!currentTarget.contains(relatedTarget)) setIsAtMenu(false);
          }}
        >
          {hasMessages ? (
            <MenuStopContext.Provider value={menuStop}>{messageList}</MenuStopContext.Provider>
          ) : (
            <ChatPlaceholder state={getPlaceholderState()} />
          )}
          {hasMessages && !isFollowing && (!isHeld || unread > 0) && (
            <ScrollToBotBtn unread={unread} onClick={jumpToLatest} />
          )}
        </div>
        {connectionNotice && (
          <div className={styles.connection}>
            <Loader size={20}>{t(connectionNotice)}</Loader>
          </div>
        )}
        {showInput && <ChatTimeoutNotice endsAt={chatOpen ? timeoutEnd : null} />}
        {notice}
        {insteadOfField}
        {showInput && !insteadOfField && (
          <ChatTextField
            enabled={chatOpen && !timeoutEnd}
            focusInput={focusInput}
            isConnected={connection === 'connected'}
            disabledPlaceholder={
              chatOpen && timeoutEnd
                ? t(Localization.Frontend.Chat.timeoutPlaceholder)
                : inputDisabledPlaceholder
            }
            // eslint-disable-next-line react/jsx-props-no-spreading
            {...field}
          />
        )}
        {desktop && (
          <ResizeHandle width={width} defaultWidth={DEFAULT_CHAT_WIDTH} onResize={resize} />
        )}
      </div>
      <div className={styles.chatAccessibilityHidden} role="status">
        <span key={spoken.id}>{spoken.text}</span>
      </div>
    </ErrorBoundary>
  );
};
