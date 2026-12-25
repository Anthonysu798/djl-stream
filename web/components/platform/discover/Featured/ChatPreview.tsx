import { FC, useRef } from 'react';
import { ChatMessage } from '../../../../interfaces/chat-message.model';
import { MessageType } from '../../../../interfaces/socket-events';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { messageText } from '../../../../utils/messageText';
import { useTranslation } from '../../../../utils/useTranslation';
import { useInView } from '../useInView';
import { useLoaded } from '../useLoaded';
import styles from './Featured.module.scss';

const { Discover } = Localization.Platform;

// Calm on purpose: everybody who has the home page open asks for this.
const REFRESH_EVERY = 20_000;
const MOST = 30;

// What is being said in a channel, to read only. Nothing is asked for where
// there is no room to show it.
export const ChatPreview: FC<{ handle: string }> = ({ handle }) => {
  const { t } = useTranslation();
  const root = useRef<HTMLDivElement>(null);
  const isShown = useInView(root);
  const { data, error } = useLoaded<ChatMessage[]>(
    isShown ? `chat:${handle}` : null,
    () => platformApi.getChannelChat(handle),
    REFRESH_EVERY,
  );
  const messages = data
    ?.filter(({ type, user, body }) => type === MessageType.CHAT && user && body)
    .slice(-MOST);

  return (
    <div ref={root} className={styles.chat}>
      <h3>{t(Discover.chat)}</h3>
      {(messages?.length === 0 || error) && (
        <p className={styles.silence}>{t(Discover.noMessages)}</p>
      )}
      {messages?.length > 0 && (
        <ul>
          {messages.map(({ id, user, body }) => (
            <li key={id}>
              <b data-color={user.displayColor} dir="auto">
                {user.displayName}
              </b>{' '}
              <span dir="auto">{messageText(body)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
};
