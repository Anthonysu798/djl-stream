import { createContext, FC, useContext, useEffect, useState } from 'react';
import { Dropdown, DropdownProps, MenuProps } from 'antd';
import {
  Clock01Icon,
  Flag01Icon,
  UserBlock01Icon,
  ViewOffSlashIcon,
} from '@hugeicons/core-free-icons';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { ChatRole } from '../../../interfaces/user.model';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { TIMEOUTS } from '../../../utils/chatTimeout';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import {
  keepEnter,
  menuId,
  MessageMenuButton,
} from '../../chat/ChatModerationActionMenu/MessageMenuButton';
import type { MessageMenuProps } from '../../chat/ChatUserMessage/ChatUserMessage';
import { Icon } from '../../ui/Icon/Icon';
import { ConfirmDialog } from '../creator/ConfirmDialog';
import { errorKey } from '../errors';

const { Channel } = Localization.Platform;
const copy = Localization.Frontend.Moderation;

const PRESETS = [...TIMEOUTS, { minutes: 24 * 60, label: Channel.oneDay }];

// Long enough to see that it was the wrong person, and to get to the button.
const UNDO_TIME = 8000;

// Which channel it is, and what the reader is there. Without a role they can only
// report something, which outlives the message.
export const ModerationContext = createContext<{
  handle: string;
  role?: ChatRole;
  userId?: string;
  onReport: (message: ChatMessage) => void;
}>(null);

// What can be done about a message and the person who wrote it. Whatever the owner and
// the moderators of a channel do can be taken back.
export const ChannelMessageMenu: FC<MessageMenuProps> = ({
  message,
  startsOpen = false,
  onBusy,
}) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { handle, role, userId, onReport } = useContext(ModerationContext);
  const [isOpen, setIsOpen] = useState(startsOpen);
  const [isBanning, setIsBanning] = useState(false);
  const { id, displayName: name, role: authorRole, isBot } = message.user;

  const isBusy = isOpen || isBanning;
  useEffect(() => onBusy?.(isBusy), [isBusy]);

  const onOpenChange: DropdownProps['onOpenChange'] = (open, info) => {
    returnMenuFocus(open, info);
    setIsOpen(open);
  };

  // Runs it, says so, and offers to take it back.
  const act = async (
    action: () => Promise<void>,
    done: string,
    undo: () => Promise<void>,
    undone: string,
  ): Promise<boolean> => {
    const tell = async (what: () => Promise<void>, title: string, takeBack?: () => void) => {
      try {
        await what();
        toast({
          type: 'success',
          title,
          duration: takeBack && UNDO_TIME,
          action: takeBack && { label: t(copy.undo), onClick: takeBack },
        });
        return true;
      } catch (error) {
        toast({ type: 'error', title: t(errorKey(error)) });
        return false;
      }
    };
    return tell(action, done, () => {
      tell(undo, undone);
    });
  };

  const hide = () =>
    act(
      () => platformApi.hideChannelMessages(handle, { ids: [message.id], visible: false }),
      t(copy.messageHidden),
      () => platformApi.hideChannelMessages(handle, { ids: [message.id], visible: true }),
      t(copy.messageRestored),
    );

  const keepOut = (done: string, minutes?: number) =>
    act(
      () => platformApi.banFromChannel(handle, name, { minutes }),
      done,
      () => platformApi.unbanFromChannel(handle, name),
      t(copy.canWriteAgain, { name }),
    );

  // Nobody can be locked out of a chat they run, except a moderator by the owner.
  const canKeepOut =
    role &&
    id !== userId &&
    !isBot &&
    authorRole !== 'owner' &&
    (role === 'owner' || authorRole !== 'moderator');

  const items: MenuProps['items'] = [];
  if (role) {
    items.push({
      key: 'hide',
      icon: <Icon icon={ViewOffSlashIcon} size={16} />,
      label: t(copy.hideMessage),
      onClick: hide,
    });
  }
  if (id !== userId) {
    items.push({
      key: 'report',
      icon: <Icon icon={Flag01Icon} size={16} />,
      label: t(Channel.reportMessage),
      onClick: () => onReport(message),
    });
  }
  if (canKeepOut) {
    items.push(
      { type: 'divider' },
      {
        key: 'timeout',
        type: 'group',
        label: t(copy.timeOut),
        children: PRESETS.map(({ minutes, label }) => ({
          key: `timeout-${minutes}`,
          icon: <Icon icon={Clock01Icon} size={16} />,
          label: t(label),
          onClick: () => keepOut(t(copy.timedOut, { name }), minutes),
        })),
      },
      { type: 'divider' },
      {
        key: 'ban',
        icon: <Icon icon={UserBlock01Icon} size={16} />,
        label: t(Channel.ban),
        danger: true,
        onClick: () => setIsBanning(true),
      },
    );
  }

  return (
    <>
      <Dropdown
        autoFocus
        open={isOpen}
        onOpenChange={onOpenChange}
        menu={{ id: menuId(message.id), items, onClick: keepEnter }}
        trigger={['click']}
        placement="bottomRight"
      >
        <MessageMenuButton name={name} messageId={message.id} isViewer={!role} />
      </Dropdown>
      <ConfirmDialog
        open={isBanning}
        title={t(copy.banTitle, { name })}
        confirmLabel={t(copy.banConfirm)}
        onClose={() => setIsBanning(false)}
        onConfirm={() => keepOut(t(copy.userBanned, { name }))}
      >
        {t(Channel.banText, { name })}
      </ConfirmDialog>
    </>
  );
};
