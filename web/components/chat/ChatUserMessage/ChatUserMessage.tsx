import { ComponentType, FC, memo, useEffect, useMemo, useState } from 'react';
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
  // The menu of a moderator where the chat has its own moderation.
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

const urlMatcher = new UrlMatcher('url', { customTLDs: ['online'] });
const emojiMatcher = new ChatMessageEmojiMatcher('emoji', { className: 'emoji' });

type ModeratorToolsProps = Pick<
  ChatUserMessageProps,
  'message' | 'messageMenu' | 'isAuthorModerator' | 'isAuthorBot' | 'onHold'
>;

// Every message has the button, but a menu with its dialogs only the one that
// somebody asked about. Meanwhile the chat holds still: the message would leave
// under the pointer, and take an open dialog with it.
const ModeratorTools: FC<ModeratorToolsProps> = ({
  message,
  messageMenu: MessageMenu,
  isAuthorModerator,
  isAuthorBot,
  onHold,
}) => {
  const { id, user } = message;
  const accessToken = useAtomValue(accessTokenAtom);
  const [isAsked, setIsAsked] = useState(false);
  const [isPointed, setIsPointed] = useState(false);
  const [isFocused, setIsFocused] = useState(false);
  const [isBusy, setIsBusy] = useState(false);
  const holds = isPointed || isFocused || isBusy;

  useEffect(() => {
    if (!holds) return undefined;
    onHold?.(id, true);
    return () => onHold?.(id, false);
  }, [holds, id, onHold]);

  const menu = () => {
    if (!isAsked) {
      return <MessageMenuButton name={user.displayName} onClick={() => setIsAsked(true)} />;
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
      // With the keyboard, and not when a click has left the focus behind.
      onFocus={event => setIsFocused(event.target.matches(':focus-visible'))}
      onBlur={() => setIsFocused(false)}
    >
      {menu()}
    </span>
  );
};

const Message: FC<ChatUserMessageProps> = ({
  message,
  highlightString,
  showModeratorMenu,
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
    <div
      className={cn(
        styles.message,
        {
          [styles.grouped]: sameUserAsLast,
          [styles.continues]: sameUserAsNext,
          [styles.own]: sentBySelf,
          [styles.mention]: isMention,
          [styles.moderated]: showModeratorMenu,
        },
        'chat-message_user',
      )}
      style={authorStyle(displayColor)}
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
        {showModeratorMenu && (
          <ModeratorTools
            message={message}
            messageMenu={messageMenu}
            isAuthorModerator={isAuthorModerator}
            isAuthorBot={isAuthorBot}
            onHold={onHold}
          />
        )}
      </div>
    </div>
  );
};

export const ChatUserMessage = memo(Message);
