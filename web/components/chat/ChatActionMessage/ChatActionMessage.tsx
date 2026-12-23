import { FC } from 'react';
import styles from './ChatActionMessage.module.scss';

/* eslint-disable react/no-danger */
export type ChatActionMessageProps = {
  body: string;
};

export const ChatActionMessage: FC<ChatActionMessageProps> = ({ body }) => (
  <div className={styles.action}>
    <div
      id="djl-stream-chat-action-message-text"
      dangerouslySetInnerHTML={{ __html: body }}
      className={styles.text}
    />
  </div>
);
