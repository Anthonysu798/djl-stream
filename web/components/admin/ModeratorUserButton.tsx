import { FC } from 'react';
import { Button } from 'antd';
import { useTranslation } from 'next-export-i18n';
import { Shield01Icon } from '@hugeicons/core-free-icons';
import { User } from '../../types/chat';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import { useUserActions } from './data/useUserActions';

export type ModeratorUserButtonProps = {
  user: User;
  // Called once the change has gone through.
  onClick?: () => void;
};

export const ModeratorUserButton: FC<ModeratorUserButtonProps> = ({ user, onClick }) => {
  const { t } = useTranslation();
  const { Users } = Localization.Admin;
  const { toggleModerator } = useUserActions(user, onClick);

  return (
    <Button size="small" icon={<Icon icon={Shield01Icon} size={15} />} onClick={toggleModerator}>
      {t(user.scopes?.includes('MODERATOR') ? Users.demote : Users.promote)}
    </Button>
  );
};
