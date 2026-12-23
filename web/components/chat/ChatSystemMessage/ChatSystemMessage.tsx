import { FC, useMemo } from 'react';
import cn from 'classnames';
import { Interweave } from 'interweave';
import { UrlMatcher } from 'interweave-autolink';
import { Megaphone01Icon } from '@hugeicons/core-free-icons';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ChatSystemMessage.module.scss';
import { ChatMessageHighlightMatcher } from '../ChatUserMessage/customMatcher';

export type ChatSystemMessageProps = {
  message: ChatMessage;
  highlightString: string;
};

export const ChatSystemMessage: FC<ChatSystemMessageProps> = ({
  message: {
    body,
    user: { displayName },
  },
  highlightString,
}) => {
  const matchers = useMemo(
    () => [
      new UrlMatcher('url', { customTLDs: ['online'] }),
      new ChatMessageHighlightMatcher('highlight', { highlightString }),
    ],
    [highlightString],
  );

  return (
    <div className={cn([styles.system, 'chat-message_system'])}>
      <div className={styles.sender}>
        <Icon icon={Megaphone01Icon} size={15} />
        <span className={styles.name}>{displayName}</span>
      </div>
      <Interweave className={styles.body} content={body} matchers={matchers} />
    </div>
  );
};
