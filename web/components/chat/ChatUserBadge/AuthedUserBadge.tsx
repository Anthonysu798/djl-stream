import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { CheckmarkBadge01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { ChatUserBadge } from './ChatUserBadge';

export type AuthedUserBadgeProps = {
  userColor: number;
};

export const AuthedUserBadge: FC<AuthedUserBadgeProps> = ({ userColor }) => {
  const { t } = useTranslation();
  return (
    <ChatUserBadge
      badge={<Icon icon={CheckmarkBadge01Icon} size={14} />}
      userColor={userColor}
      title={t(Localization.Frontend.Chat.badgeAuthenticated)}
    />
  );
};
