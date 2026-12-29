import { Button, Dropdown, DropdownProps, MenuProps, message } from 'antd';
import { useAtomValue } from 'jotai';
import { FC, useEffect, useState } from 'react';
import {
  Clock01Icon,
  InformationCircleIcon,
  UndoIcon,
  UserBlock01Icon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { formatTimeLeft, timeoutEnd, TIMEOUTS, useTimeLeft } from '../../../utils/chatTimeout';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { clockSkewAtom } from '../../stores/ClientConfigStore';
import { Icon } from '../../ui/Icon/Icon';
import { Modal } from '../../ui/Modal/Modal';
import { ChatModerationDetailsModal } from '../ChatModerationDetailsModal/ChatModerationDetailsModal';
import { banUser, getUserTimeout, setMessageVisibility, timeOutUser } from '../moderationActions';
import { Localization } from '../../../types/localization';
import { keepEnter, menuId, MessageMenuButton } from './MessageMenuButton';
import styles from './ChatModerationActionMenu.module.scss';

const copy = Localization.Frontend.Moderation;
const UNDO_SECONDS = 6;

export type ChatModerationActionMenuProps = {
  accessToken: string;
  messageID: string;
  userID: string;
  userDisplayName: string;
  // Only the admin can time out moderators, and nobody a bot.
  canTimeOut?: boolean;
  startsOpen?: boolean;
  // Whether the menu or one of its dialogs is open.
  onBusy?: (isBusy: boolean) => void;
};

export const ChatModerationActionMenu: FC<ChatModerationActionMenuProps> = ({
  messageID,
  userID,
  userDisplayName,
  accessToken,
  canTimeOut = true,
  startsOpen = false,
  onBusy,
}) => {
  const { t } = useTranslation();
  const clockSkew = useAtomValue(clockSkewAtom);
  const [isOpen, setIsOpen] = useState(startsOpen);
  const [showDetails, setShowDetails] = useState(false);
  const [showBan, setShowBan] = useState(false);
  const [banning, setBanning] = useState(false);
  // Asked for when the menu opens: undefined until the answer is here.
  const [timeout, setTimeoutState] = useState<{ until?: string }>();
  const timeoutLeft = useTimeLeft(timeoutEnd(timeout?.until, Number(clockSkew)));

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

  const onOpenChange: DropdownProps['onOpenChange'] = (open, info) => {
    returnMenuFocus(open, info);
    setIsOpen(open);
  };

  useEffect(() => {
    if (!isOpen || !canTimeOut) return;
    setTimeoutState(undefined);
    getUserTimeout(userID, accessToken).then(
      until => setTimeoutState({ until }),
      // The menu works without knowing.
      console.error,
    );
  }, [isOpen]);

  const isBusy = isOpen || showDetails || showBan;
  useEffect(() => onBusy?.(isBusy), [isBusy]);

  // Like hiding, this can be taken back, so it happens at once.
  const timeOut = async (minutes: number) => {
    const key = `timeout-${userID}`;
    const end = async () => {
      try {
        await timeOutUser(userID, 0, accessToken);
        message.success({ key, content: t(copy.canWriteAgain, { name: userDisplayName }) });
      } catch (error) {
        reportFailure(error);
      }
    };
    if (minutes === 0) {
      await end();
      return;
    }
    try {
      await timeOutUser(userID, minutes, accessToken);
      message.success({
        key,
        duration: UNDO_SECONDS,
        content: (
          <span className={styles.toast}>
            {t(copy.timedOut, { name: userDisplayName })}
            <Button size="small" onClick={end}>
              {t(copy.undo)}
            </Button>
          </span>
        ),
      });
    } catch (error) {
      reportFailure(error);
    }
  };

  const timeoutItems: MenuProps['items'] = [
    { type: 'divider' },
    {
      key: 'timeout',
      type: 'group',
      label: (
        <span className={styles.timeout}>
          {timeoutLeft > 0
            ? t(copy.timedOutLeft, { time: formatTimeLeft(timeoutLeft) })
            : t(copy.timeOut)}
        </span>
      ),
      children: [
        ...TIMEOUTS.map(({ minutes, label }) => ({
          key: `timeout-${minutes}`,
          icon: <Icon icon={Clock01Icon} size={16} />,
          label: t(label),
          onClick: () => timeOut(minutes),
        })),
        {
          key: 'timeout-0',
          icon: <Icon icon={UndoIcon} size={16} />,
          label: t(copy.endTimeout),
          // Always in its place, so that nothing moves when the answer comes.
          disabled: timeout && !timeout.until,
          onClick: () => timeOut(0),
        },
      ],
    },
  ];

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
    ...(canTimeOut ? timeoutItems : []),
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
        open={isOpen}
        onOpenChange={onOpenChange}
        menu={{ id: menuId(messageID), items, onClick: keepEnter }}
        trigger={['click']}
        placement="bottomRight"
      >
        <MessageMenuButton name={userDisplayName} messageId={messageID} />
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
