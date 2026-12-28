import { FC } from 'react';
import { Button, Dropdown, MenuProps } from 'antd';
import {
  Clock01Icon,
  Delete02Icon,
  MoreHorizontalIcon,
  Shield01Icon,
  UndoIcon,
  UserAccountIcon,
  UserBlock01Icon,
  UserCheck01Icon,
} from '@hugeicons/core-free-icons';
import { TIMEOUTS } from '../../utils/chatTimeout';
import { returnMenuFocus } from '../../utils/returnMenuFocus';
import { useTranslation } from '../../utils/useTranslation';
import { User } from '../../types/chat';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import { nameOf } from './data/nameOf';
import { RowActions } from './data/RowActions';
import { useUserActions } from './data/useUserActions';

export type UserActionsDropdownProps = {
  user: User;
  onChanged?: () => void;
};

// The per-user moderation actions behind one button at the end of a row.
export const UserActionsDropdown: FC<UserActionsDropdownProps> = ({ user, onChanged }) => {
  const { t } = useTranslation();
  const { Users } = Localization.Admin;
  const { Moderation } = Localization.Frontend;
  const { Safety } = Localization.Platform;
  const { toggleBan, toggleModerator, timeOut, remove } = useUserActions(user, onChanged);

  const timeoutItems: MenuProps['items'] = [
    { type: 'divider' },
    {
      key: 'timeout',
      type: 'group',
      label: t(Moderation.timeOut),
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
          label: t(Moderation.endTimeout),
          disabled: !user.timeoutUntil,
          onClick: () => timeOut(0),
        },
      ],
    },
  ];

  return (
    <RowActions>
      <Dropdown
        autoFocus
        onOpenChange={returnMenuFocus}
        trigger={['click']}
        placement="bottomRight"
        menu={{
          items: [
            {
              key: 'moderator',
              icon: <Icon icon={Shield01Icon} size={16} />,
              label: t(user.scopes?.includes('MODERATOR') ? Users.demote : Users.promote),
              onClick: toggleModerator,
            },
            {
              key: 'ban',
              icon: <Icon icon={user.disabledAt ? UserCheck01Icon : UserBlock01Icon} size={16} />,
              label: t(user.disabledAt ? Users.unban : Users.ban),
              onClick: toggleBan,
            },
            ...(user.isBot || user.disabledAt ? [] : timeoutItems),
            { type: 'divider' },
            // The user of an account goes with the account, and only there.
            user.account
              ? {
                  key: 'account',
                  icon: <Icon icon={UserAccountIcon} size={16} />,
                  label: (
                    <a href={`/admin/platform/accounts/?id=${encodeURIComponent(user.account.id)}`}>
                      {t(Safety.manageAccount)}
                    </a>
                  ),
                }
              : {
                  key: 'delete',
                  danger: true,
                  icon: <Icon icon={Delete02Icon} size={16} />,
                  label: t(Users.delete),
                  onClick: remove,
                },
          ],
        }}
      >
        <Button
          type="text"
          aria-label={t(Users.actionsFor, { name: nameOf(user) })}
          icon={<Icon icon={MoreHorizontalIcon} />}
        />
      </Dropdown>
    </RowActions>
  );
};
