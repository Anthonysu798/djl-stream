import { FC } from 'react';
import { Tooltip } from 'antd';
import dynamic from 'next/dynamic';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import styles from './ChatMenu.module.scss';

const { Header } = Localization.Frontend;

// Lazy loaded components

const UserDropdown = dynamic(
  () => import('../../common/UserDropdown/UserDropdown').then(mod => mod.UserDropdown),
  {
    ssr: false,
  },
);

export type ChatMenuProps = {
  id: string;
  chatAvailable: boolean;
  chatDisabled: boolean;
  // Whether there is a chat beside the menu that can be put away.
  showToggleChatOption?: boolean;
};

// Who somebody is in the chat of the server and what they can do with it, or
// that there is no chat right now.
export const ChatMenu: FC<ChatMenuProps> = ({
  id,
  chatAvailable,
  chatDisabled,
  showToggleChatOption = false,
}) => {
  const { t } = useTranslation();
  if (chatDisabled) return null;
  if (chatAvailable) {
    return <UserDropdown id={id} hideTitleOnMobile showToggleChatOption={showToggleChatOption} />;
  }
  return (
    <Tooltip
      classNames={{ root: styles.toolTip }}
      title={t(Header.chatWillBeAvailable)}
      placement="left"
    >
      <span className={styles.offline} id="djl-stream-chat-offline-text">
        {t(Header.chatOffline)}
      </span>
    </Tooltip>
  );
};
