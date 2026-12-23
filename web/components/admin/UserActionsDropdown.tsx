import { FC } from 'react';
import { Button, Dropdown } from 'antd';
import {
  Delete02Icon,
  MoreHorizontalIcon,
  Shield01Icon,
  UserBlock01Icon,
  UserCheck01Icon,
} from '@hugeicons/core-free-icons';
import { returnMenuFocus } from '../../utils/returnMenuFocus';
import { useTranslation } from '../../utils/useTranslation';
import { User } from '../../types/chat';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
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
  const { toggleBan, toggleModerator, remove } = useUserActions(user, onChanged);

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
            { type: 'divider' },
            {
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
          aria-label={t(Users.actionsFor, { name: user.displayName })}
          icon={<Icon icon={MoreHorizontalIcon} />}
        />
      </Dropdown>
    </RowActions>
  );
};
