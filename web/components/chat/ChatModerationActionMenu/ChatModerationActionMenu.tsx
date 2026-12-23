import { Button, Dropdown, MenuProps, message } from 'antd';
import { FC, useState } from 'react';
import {
  InformationCircleIcon,
  MoreHorizontalIcon,
  UserBlock01Icon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { Modal } from '../../ui/Modal/Modal';
import { ChatModerationDetailsModal } from '../ChatModerationDetailsModal/ChatModerationDetailsModal';
import { banUser, setMessageVisibility } from '../moderationActions';
import { Localization } from '../../../types/localization';
import styles from './ChatModerationActionMenu.module.scss';

const copy = Localization.Frontend.Moderation;
const UNDO_SECONDS = 6;

export type ChatModerationActionMenuProps = {
  accessToken: string;
  messageID: string;
  userID: string;
  userDisplayName: string;
};

export const ChatModerationActionMenu: FC<ChatModerationActionMenuProps> = ({
  messageID,
  userID,
  userDisplayName,
  accessToken,
}) => {
  const { t } = useTranslation();
  const [showDetails, setShowDetails] = useState(false);
  const [showBan, setShowBan] = useState(false);
  const [banning, setBanning] = useState(false);

  const reportFailure = (error: Error) => {
    console.error(error);
    message.error(t(copy.failed));
  };

  // Hiding can be taken back, so it happens at once and offers an undo. The
  // toast outlives this row, which leaves the list as soon as it is hidden.
  const hideMessage = async () => {
    const key = `hidden-${messageID}`;
    const restore = async () => {
      try {
        await setMessageVisibility(messageID, true, accessToken);
        message.success({ key, content: t(copy.messageRestored) });
      } catch (error) {
        reportFailure(error);
      }
    };
    try {
      await setMessageVisibility(messageID, false, accessToken);
      message.success({
        key,
        duration: UNDO_SECONDS,
        content: (
          <span className={styles.toast}>
            {t(copy.messageHidden)}
            <Button size="small" onClick={restore}>
              {t(copy.undo)}
            </Button>
          </span>
        ),
      });
    } catch (error) {
      reportFailure(error);
    }
  };

  const confirmBan = async () => {
    setBanning(true);
    try {
      await banUser(userID, accessToken);
      setShowBan(false);
      message.success(t(copy.userBanned, { name: userDisplayName }));
    } catch (error) {
      reportFailure(error);
    }
    setBanning(false);
  };

  const items: MenuProps['items'] = [
    {
      key: 'hide-message',
      icon: <Icon icon={ViewOffSlashIcon} size={16} />,
      label: t(copy.hideMessage),
      onClick: hideMessage,
    },
    {
      key: 'more-info',
      icon: <Icon icon={InformationCircleIcon} size={16} />,
      label: t(copy.userDetails),
      onClick: () => setShowDetails(true),
    },
    { type: 'divider' },
    {
      key: 'ban-user',
      icon: <Icon icon={UserBlock01Icon} size={16} />,
      label: t(copy.banUser),
      danger: true,
      onClick: () => setShowBan(true),
    },
  ];

  return (
    <>
      <Dropdown
        autoFocus
        onOpenChange={returnMenuFocus}
        menu={{ items }}
        trigger={['click']}
        placement="bottomRight"
      >
        <button
          type="button"
          className={styles.trigger}
          aria-label={t(copy.menuLabel, { name: userDisplayName })}
        >
          <Icon icon={MoreHorizontalIcon} size={16} />
        </button>
      </Dropdown>
      <Modal
        title={userDisplayName}
        open={showDetails}
        width="520px"
        handleCancel={() => setShowDetails(false)}
      >
        <ChatModerationDetailsModal userId={userID} accessToken={accessToken} />
      </Modal>
      <Modal
        title={t(copy.banTitle, { name: userDisplayName })}
        open={showBan}
        width="400px"
        handleCancel={() => setShowBan(false)}
        footer={
          <>
            <Button onClick={() => setShowBan(false)}>{t(copy.cancel)}</Button>
            <Button danger type="primary" loading={banning} onClick={confirmBan}>
              {t(copy.banConfirm)}
            </Button>
          </>
        }
      >
        <p>{t(copy.banDescription)}</p>
      </Modal>
    </>
  );
};
