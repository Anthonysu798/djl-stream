import { ComponentType, FC, memo, useEffect, useMemo, useRef, useState } from 'react';
import cn from 'classnames';
import { useAtomValue } from 'jotai';
import dynamic from 'next/dynamic';
import { Interweave } from 'interweave';
import { UrlMatcher } from 'interweave-autolink';
import { useSelectedLanguage } from '../../../utils/i18n';
import { useTranslation } from '../../../utils/useTranslation';
import { ChatMessageHighlightMatcher } from './customMatcher';
import { ChatMessageEmojiMatcher } from './emojiMatcher';
import styles from './ChatUserMessage.module.scss';
import { formatClock, formatTimestamp, isOnlyEmoji } from './messageFmt';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { accessTokenAtom } from '../../stores/ClientConfigStore';
import { AuthedUserBadge } from '../ChatUserBadge/AuthedUserBadge';
import { ModerationBadge } from '../ChatUserBadge/ModerationBadge';
import { BotUserBadge } from '../ChatUserBadge/BotUserBadge';
import { OwnerBadge } from '../ChatUserBadge/OwnerBadge';
import { LevelBadge } from '../../platform/LevelBadge/LevelBadge';
import { MessageMenuButton } from '../ChatModerationActionMenu/MessageMenuButton';
import { authorStyle } from '../useAuthorGround';
import { Localization } from '../../../types/localization';

// Lazy loaded components

const ChatModerationActionMenu = dynamic(
  () =>
    import('../ChatModerationActionMenu/ChatModerationActionMenu').then(
      mod => mod.ChatModerationActionMenu,
    ),
  {
    ssr: false,
    loading: () => <MessageMenuButton name="" />,
  },
);

export type MessageMenuProps = {
  message: ChatMessage;
  // For a menu that is only made once somebody has asked for it.
  startsOpen?: boolean;
  // Whether it, or a dialog of it, is open.
  onBusy?: (isBusy: boolean) => void;
};

export type ChatUserMessageProps = {
  message: ChatMessage;
  showModeratorMenu: boolean;
  // Whether somebody who does not moderate can report it, in the same menu.
  canReport?: boolean;
  // The menu where the chat has its own moderation.
  messageMenu?: ComponentType<MessageMenuProps>;
  highlightString: string;
  sentBySelf: boolean;
  sameUserAsLast: boolean;
  sameUserAsNext?: boolean;
  isAuthorModerator: boolean;
  isAuthorAuthenticated: boolean;
  isAuthorBot: boolean;
  // Somebody turns to this message, or away from it.
  onHold?: (id: string, holds: boolean) => void;
};

// How long the menu can be opened after a tap on the message.
const PICK_TIME = 4000;

const urlMatcher = new UrlMatcher('url', { customTLDs: ['online'] });
const emojiMatcher = new ChatMessageEmojiMatcher('emoji', { className: 'emoji' });

type MessageToolsProps = Pick<
  ChatUserMessageProps,
  'message' | 'messageMenu' | 'isAuthorModerator' | 'isAuthorBot' | 'onHold'
> & {
  isViewer: boolean;
  // Whether the reader is at this message, with the keyboard or after a tap.
  isAttended: boolean;
};

// Every message has the button, but a menu with its dialogs only the one that
// somebody asked about. Meanwhile the chat holds still: the message would leave
// under the pointer, and take an open dialog with it.
const MessageTools: FC<MessageToolsProps> = ({
  message,
  messageMenu: MessageMenu,
  isAuthorModerator,
  isAuthorBot,
  isViewer,
  isAttended,
  onHold,
}) => {
  const { id, user } = message;
  const accessToken = useAtomValue(accessTokenAtom);
  const [isAsked, setIsAsked] = useState(false);
  const [isPointed, setIsPointed] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const holds = isPointed || isBusy || isAttended;

  useEffect(() => {
    if (!holds) return undefined;
    onHold?.(id, true);
    return () => onHold?.(id, false);
  }, [holds, id, onHold]);

  const menu = () => {
    if (!isAsked) {
      return (
        <MessageMenuButton
          name={user.displayName}
          isViewer={isViewer}
          messageId={id}
          onClick={() => setIsAsked(true)}
        />
      );
    }
    return MessageMenu ? (
      <MessageMenu message={message} startsOpen onBusy={setIsBusy} />
    ) : (
      <ChatModerationActionMenu
        messageID={id}
        accessToken={accessToken}
        userID={user.id}
        userDisplayName={user.displayName}
        canTimeOut={!isAuthorModerator && !isAuthorBot}
        startsOpen
        onBusy={setIsBusy}
      />
    );
  };

  return (
    <span
      className={styles.menu}
      onPointerEnter={event => setIsPointed(event.pointerType === 'mouse')}
      onPointerLeave={() => setIsPointed(false)}
    >
      {menu()}
    </span>
  );
};

// Without a pointer that hovers, a tap on a message brings up its menu for a while.
// Moderators see theirs all the time. It goes away by itself, because people also tap
// on the chat to put the keyboard away, and it holds the chat still.
const usePick = () => {
  const element = useRef<HTMLDivElement>(null);
  const [isPicked, setIsPicked] = useState(false);

  useEffect(() => {
    if (!isPicked) return undefined;
    const leave = () => setIsPicked(false);
    const onPointerDown = ({ target }: PointerEvent) => {
      if (!element.current?.contains(target as Node)) leave();
    };
    const timer = setTimeout(leave, PICK_TIME);
    document.addEventListener('pointerdown', onPointerDown);
    return () => {
      clearTimeout(timer);
      document.removeEventListener('pointerdown', onPointerDown);
    };
  }, [isPicked]);

  const onClick = ({ target }: { target: EventTarget }) => {
    // The menu and its dialogs are elsewhere on the page.
    if (!element.current?.contains(target as Node)) return;
    if (window.matchMedia?.('(hover: none)').matches) setIsPicked(true);
  };
  return { element, isPicked, onClick };
};

const Message: FC<ChatUserMessageProps> = ({
  message,
  highlightString,
  showModeratorMenu,
  canReport = false,
  messageMenu,
  sentBySelf,
  sameUserAsLast,
  sameUserAsNext = false,
  isAuthorModerator,
  isAuthorAuthenticated,
  isAuthorBot,
  onHold,
}) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { body, user, timestamp } = message;
  const { displayName, displayColor, createdAt, level, role } = user;
  const { element, isPicked, onClick } = usePick();
  const [isFocused, setIsFocused] = useState(false);
  const isViewer = !showModeratorMenu && canReport && !sentBySelf;

  const { matchers, isMention, isJumbo } = useMemo(() => {
    const highlightMatcher = new ChatMessageHighlightMatcher('highlight', { highlightString });
    const plainText = new DOMParser().parseFromString(body, 'text/html').body.textContent ?? '';
    return {
      matchers: [urlMatcher, highlightMatcher, emojiMatcher],
      isMention: !sentBySelf && !!highlightMatcher.match(plainText),
      isJumbo: isOnlyEmoji(body),
    };
  }, [body, highlightString, sentBySelf]);

  const clock = formatClock(timestamp, lang);
  const fullTimestamp = formatTimestamp(timestamp, lang);

  return (
    // The button is there without it for the keyboard and screen readers.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
    <div
      ref={element}
      className={cn(
        styles.message,
        {
          [styles.grouped]: sameUserAsLast,
          [styles.continues]: sameUserAsNext,
          [styles.own]: sentBySelf,
          [styles.mention]: isMention,
          [styles.moderated]: showModeratorMenu,
          [styles.reportable]: isViewer,
          [styles.picked]: isViewer && isPicked,
        },
        'chat-message_user',
      )}
      style={authorStyle(displayColor)}
      onClick={isViewer ? onClick : undefined}
      // With the keyboard, and not when a click has left the focus behind.
      onFocus={event => setIsFocused(event.target.matches(':focus-visible'))}
      onBlur={() => setIsFocused(false)}
    >
      <div className={styles.header}>
        <span
          className={styles.name}
          title={t(Localization.Frontend.Chat.firstJoined, {
            name: displayName,
            date: formatTimestamp(createdAt, lang),
          })}
        >
          {displayName}
        </span>
        {role === 'owner' && <OwnerBadge userColor={displayColor} />}
        {isAuthorModerator && <ModerationBadge userColor={displayColor} />}
        {/* Everybody in the chat of a channel has an account, and a level instead. */}
        {isAuthorAuthenticated && !level && <AuthedUserBadge userColor={displayColor} />}
        {isAuthorBot && <BotUserBadge userColor={displayColor} />}
        {level > 0 && <LevelBadge level={level} />}
        <span className={styles.touchTime} aria-hidden="true">
          {clock}
        </span>
      </div>
      <Interweave
        className={cn(styles.body, isJumbo && styles.jumbo)}
        content={body}
        matchers={matchers}
      />
      <div className={styles.tools}>
        {clock && (
          <time
            className={styles.time}
            dateTime={new Date(timestamp).toISOString()}
            title={fullTimestamp}
          >
            {clock}
          </time>
        )}
        {(showModeratorMenu || isViewer) && (
          <MessageTools
            message={message}
            messageMenu={messageMenu}
            isAuthorModerator={isAuthorModerator}
            isAuthorBot={isAuthorBot}
            isViewer={isViewer}
            isAttended={isFocused || isPicked}
            onHold={onHold}
          />
        )}
      </div>
    </div>
  );
};

export const ChatUserMessage = memo(Message);
