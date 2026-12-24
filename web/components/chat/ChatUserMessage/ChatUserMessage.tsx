import { FC, memo, useMemo } from 'react';
import cn from 'classnames';
import { Tooltip } from 'antd';
import { useAtomValue } from 'jotai';
import dynamic from 'next/dynamic';
import { Interweave } from 'interweave';
import { UrlMatcher } from 'interweave-autolink';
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
  },
);

export type ChatUserMessageProps = {
  message: ChatMessage;
  showModeratorMenu: boolean;
  highlightString: string;
  sentBySelf: boolean;
  sameUserAsLast: boolean;
  sameUserAsNext?: boolean;
  isAuthorModerator: boolean;
  isAuthorAuthenticated: boolean;
  isAuthorBot: boolean;
};

const urlMatcher = new UrlMatcher('url', { customTLDs: ['online'] });
const emojiMatcher = new ChatMessageEmojiMatcher('emoji', { className: 'emoji' });

const Message: FC<ChatUserMessageProps> = ({
  message,
  highlightString,
  showModeratorMenu,
  sentBySelf,
  sameUserAsLast,
  sameUserAsNext = false,
  isAuthorModerator,
  isAuthorAuthenticated,
  isAuthorBot,
}) => {
  const { t } = useTranslation();
  const { id: messageId, body, user, timestamp } = message;
  const { id: userId, displayName, displayColor, createdAt } = user;
  const accessToken = useAtomValue(accessTokenAtom);

  const { matchers, isMention, isJumbo } = useMemo(() => {
    const highlightMatcher = new ChatMessageHighlightMatcher('highlight', { highlightString });
    const plainText = new DOMParser().parseFromString(body, 'text/html').body.textContent ?? '';
    return {
      matchers: [urlMatcher, highlightMatcher, emojiMatcher],
      isMention: !sentBySelf && !!highlightMatcher.match(plainText),
      isJumbo: isOnlyEmoji(body),
    };
  }, [body, highlightString, sentBySelf]);

  const clock = formatClock(timestamp);
  const fullTimestamp = formatTimestamp(timestamp);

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
        <Tooltip
          title={t(Localization.Frontend.Chat.firstJoined, {
            name: displayName,
            date: formatTimestamp(createdAt),
          })}
          placement="topLeft"
          mouseEnterDelay={0.8}
        >
          <span className={styles.name}>{displayName}</span>
        </Tooltip>
        {isAuthorModerator && <ModerationBadge userColor={displayColor} />}
        {isAuthorAuthenticated && <AuthedUserBadge userColor={displayColor} />}
        {isAuthorBot && <BotUserBadge userColor={displayColor} />}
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
          <ChatModerationActionMenu
            messageID={messageId}
            accessToken={accessToken}
            userID={userId}
            userDisplayName={displayName}
            canTimeOut={!isAuthorModerator && !isAuthorBot}
          />
        )}
      </div>
    </div>
  );
};

export const ChatUserMessage = memo(Message);
