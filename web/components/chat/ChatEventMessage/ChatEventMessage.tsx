import { FC } from 'react';
import { Login01Icon, Logout01Icon } from '@hugeicons/core-free-icons';
import { ModerationBadge } from '../ChatUserBadge/ModerationBadge';
import { ChatNotice } from '../ChatNotice/ChatNotice';
import { authorStyle } from '../useAuthorGround';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';

import styles from './ChatEventMessage.module.scss';

export enum ChatEventType {
  Join = 'join',
  Part = 'part',
}

const variants = {
  [ChatEventType.Join]: {
    icon: Login01Icon,
    translationKey: Localization.Frontend.Chat.userJoined,
    defaultText: 'joined the chat.',
  },
  [ChatEventType.Part]: {
    icon: Logout01Icon,
    translationKey: Localization.Frontend.Chat.userLeft,
    defaultText: 'left the chat.',
  },
};

export type ChatEventMessageProps = {
  type: ChatEventType;
  isAuthorModerator: boolean;
  userColor: number;
  displayName: string;
};

export const ChatEventMessage: FC<ChatEventMessageProps> = ({
  type,
  isAuthorModerator,
  userColor,
  displayName,
}) => {
  const { icon, translationKey, defaultText } = variants[type];

  return (
    <ChatNotice icon={icon}>
      <span className={styles.user} style={authorStyle(userColor)}>
        {displayName}
      </span>{' '}
      {isAuthorModerator && (
        <>
          <ModerationBadge userColor={userColor} />{' '}
        </>
      )}
      <Translation translationKey={translationKey} defaultText={defaultText} />
    </ChatNotice>
  );
};
