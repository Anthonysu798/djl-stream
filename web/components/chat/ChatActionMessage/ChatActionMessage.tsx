import { FC } from 'react';
import { Interweave } from 'interweave';
import styles from './ChatActionMessage.module.scss';

export type ChatActionMessageProps = {
  body: string;
};

export const ChatActionMessage: FC<ChatActionMessageProps> = ({ body }) => (
  <div className={styles.action}>
    <div id="djl-stream-chat-action-message-text" className={styles.text}>
      <Interweave content={body} />
    </div>
  </div>
);
