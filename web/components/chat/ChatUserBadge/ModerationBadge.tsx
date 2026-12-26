import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { SecurityCheckIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { ChatUserBadge } from './ChatUserBadge';

export type ModerationBadgeProps = {
  userColor: number;
};

export const ModerationBadge: FC<ModerationBadgeProps> = ({ userColor }) => {
  const { t } = useTranslation();
  return (
    <ChatUserBadge
      badge={<Icon icon={SecurityCheckIcon} size={14} />}
      userColor={userColor}
      title={t(Localization.Frontend.Chat.badgeModerator)}
    />
  );
};
