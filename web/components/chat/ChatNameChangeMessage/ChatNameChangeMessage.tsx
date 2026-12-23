import { FC } from 'react';
import { PencilEdit02Icon } from '@hugeicons/core-free-icons';
import { NameChangeEvent } from '../../../interfaces/socket-events';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';
import { ChatNotice } from '../ChatNotice/ChatNotice';
import { authorStyle } from '../useAuthorGround';
import styles from './ChatNameChangeMessage.module.scss';

export interface ChatNameChangeMessageProps {
  message: NameChangeEvent;
}

export const ChatNameChangeMessage: FC<ChatNameChangeMessageProps> = ({ message }) => {
  const { oldName, user } = message;
  const { displayName, displayColor } = user;

  return (
    <ChatNotice icon={PencilEdit02Icon}>
      <span>{oldName}</span>{' '}
      <Translation
        translationKey={Localization.Frontend.Chat.nameChangeText}
        id="djl-stream-name-change-is-now-known-text"
        defaultText="is now known as"
      />{' '}
      <span className={styles.name} style={authorStyle(displayColor)}>
        {displayName}
      </span>
    </ChatNotice>
  );
};
