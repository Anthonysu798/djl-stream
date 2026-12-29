import { ComponentType, FC, memo, ReactNode, useState } from 'react';
import cn from 'classnames';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import {
  ConnectedClientInfoEvent,
  FediverseEvent,
  MessageType,
  NameChangeEvent,
} from '../../../interfaces/socket-events';
import { ChatActionMessage } from '../ChatActionMessage/ChatActionMessage';
import { ChatEventMessage, ChatEventType } from '../ChatEventMessage/ChatEventMessage';
import { ChatModeratorNotification } from '../ChatModeratorNotification/ChatModeratorNotification';
import { ChatNameChangeMessage } from '../ChatNameChangeMessage/ChatNameChangeMessage';
import { ChatSocialMessage } from '../ChatSocialMessage/ChatSocialMessage';
import { ChatSystemMessage } from '../ChatSystemMessage/ChatSystemMessage';
import { ChatUserMessage, MessageMenuProps } from '../ChatUserMessage/ChatUserMessage';
import { isByModerator } from './isByModerator';
import styles from './ChatContainer.module.scss';

export type ChatRowProps = {
  message: ChatMessage;
  usernameToHighlight: string;
  chatUserId: string;
  isModerator: boolean;
  canReport: boolean;
  messageMenu?: ComponentType<MessageMenuProps>;
  // Whether the messages before and after it are by the same person.
  sameUserAsLast: boolean;
  sameUserAsNext: boolean;
  // Until when a message counts as just coming in. 0 for all the others.
  freshUntil: number;
  // Keeps the list where it is, as somebody is busy with a message.
  onHold: (id: string, holds: boolean) => void;
};

const Row: FC<ChatRowProps> = ({
  message,
  usernameToHighlight,
  chatUserId,
  isModerator,
  canReport,
  messageMenu,
  sameUserAsLast,
  sameUserAsNext,
  freshUntil,
  onHold,
}) => {
  // Only what is new when its row appears moves in, once, and not a row that was
  // scrolled away and comes back.
  const [isEntering, setIsEntering] = useState(() => Date.now() < freshUntil);

  const content = (): ReactNode => {
    const { type, user } = message;
    switch (type) {
      case MessageType.CHAT:
        return (
          <ChatUserMessage
            message={message}
            showModeratorMenu={isModerator}
            canReport={canReport}
            messageMenu={messageMenu}
            highlightString={usernameToHighlight}
            sentBySelf={user?.id === chatUserId}
            sameUserAsLast={sameUserAsLast}
            sameUserAsNext={sameUserAsNext}
            isAuthorModerator={isByModerator(message)}
            isAuthorBot={user?.isBot}
            isAuthorAuthenticated={user?.authenticated}
            onHold={onHold}
          />
        );
      case MessageType.NAME_CHANGE:
        return <ChatNameChangeMessage message={message as unknown as NameChangeEvent} />;
      case MessageType.CONNECTED_USER_INFO:
        // The list can't measure a row without any size.
        return isByModerator(message as unknown as ConnectedClientInfoEvent) ? (
          <ChatModeratorNotification />
        ) : (
          <div style={{ width: '1px', height: '1px' }} />
        );
      case MessageType.USER_JOINED:
      case MessageType.USER_PARTED:
        return (
          <ChatEventMessage
            type={type === MessageType.USER_JOINED ? ChatEventType.Join : ChatEventType.Part}
            displayName={user.displayName}
            userColor={user.displayColor}
            isAuthorModerator={isByModerator(message)}
          />
        );
      case MessageType.CHAT_ACTION:
        return <ChatActionMessage body={message.body} />;
      case MessageType.SYSTEM:
        return <ChatSystemMessage message={message} highlightString={usernameToHighlight} />;
      case MessageType.FEDIVERSE_ENGAGEMENT_FOLLOW:
      case MessageType.FEDIVERSE_ENGAGEMENT_LIKE:
      case MessageType.FEDIVERSE_ENGAGEMENT_REPOST:
        return <ChatSocialMessage message={message as unknown as FediverseEvent} />;
      default:
        return null;
    }
  };

  return (
    <div
      className={cn(styles.row, isEntering && styles.entering)}
      onAnimationEnd={isEntering ? () => setIsEntering(false) : undefined}
    >
      {content()}
    </div>
  );
};

// Only read when a row appears.
const isSame = (before: ChatRowProps, after: ChatRowProps) =>
  Object.keys(after).every(key => key === 'freshUntil' || before[key] === after[key]);

// One message, of whatever kind. A chat never stops, and with each new message the
// list goes through all its rows, so a row is only drawn again if it changed.
export const ChatRow = memo(Row, isSame);
