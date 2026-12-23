import { FC } from 'react';
import { Button } from 'antd';
import { useTranslation } from 'next-export-i18n';
import { UserBlock01Icon, UserCheck01Icon } from '@hugeicons/core-free-icons';
import { User } from '../../types/chat';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import { useUserActions } from './data/useUserActions';

export type BanUserButtonProps = {
  user: User;
  isEnabled: boolean; // = this user's current status
  label?: string;
  // Called once the change has gone through.
  onClick?: () => void;
};

export const BanUserButton: FC<BanUserButtonProps> = ({ user, isEnabled, label, onClick }) => {
  const { t } = useTranslation();
  const { Users } = Localization.Admin;
  // The caller knows the current status; the user record may be older.
  const current =
    isEnabled === !user.disabledAt ? user : { ...user, disabledAt: isEnabled ? null : new Date() };
  const { toggleBan } = useUserActions(current, onClick);

  return (
    <Button
      size="small"
      danger={isEnabled}
      className="block-user-button"
      icon={<Icon icon={isEnabled ? UserBlock01Icon : UserCheck01Icon} size={15} />}
      onClick={toggleBan}
    >
      {label || t(isEnabled ? Users.ban : Users.unban)}
    </Button>
  );
};
