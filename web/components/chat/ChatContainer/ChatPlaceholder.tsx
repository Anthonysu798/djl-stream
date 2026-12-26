import { FC } from 'react';
import {
  BubbleChatBlockedIcon,
  BubbleChatIcon,
  WifiDisconnected01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import { DotField } from '../../ui/DotField/DotField';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import styles from './ChatContainer.module.scss';

const { Chat, Header, chatDisabled, chatOffline } = Localization.Frontend;

const states = {
  empty: { icon: BubbleChatIcon, title: Chat.emptyTitle, text: Chat.emptyDescription },
  emptyReadonly: { icon: BubbleChatIcon, title: Chat.emptyTitle, text: Chat.emptyReadonly },
  offline: {
    icon: WifiDisconnected01Icon,
    title: chatOffline,
    text: Header.chatWillBeAvailable,
  },
  disabled: { icon: BubbleChatBlockedIcon, title: chatDisabled, text: Chat.disabledDescription },
};

export type ChatPlaceholderProps = {
  state: keyof typeof states | 'connecting';
};

// What fills the list while there is no message in it.
export const ChatPlaceholder: FC<ChatPlaceholderProps> = ({ state }) => {
  const { t } = useTranslation();
  if (state === 'connecting') {
    return (
      <div className={styles.placeholder}>
        <DotField origin="center" />
        <Loader>{t(Chat.connecting)}</Loader>
      </div>
    );
  }

  const { icon, title, text } = states[state];
  return (
    <div className={styles.placeholder}>
      <DotField origin="center" />
      <span className={styles.placeholderIcon}>
        <Icon icon={icon} size={22} />
      </span>
      <div className={styles.placeholderTitle}>{t(title)}</div>
      <div className={styles.placeholderText}>{t(text)}</div>
    </div>
  );
};
