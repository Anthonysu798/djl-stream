import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { BotIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { ChatUserBadge } from './ChatUserBadge';

export type BotBadgeProps = {
  userColor: number;
};

export const BotUserBadge: FC<BotBadgeProps> = ({ userColor }) => {
  const { t } = useTranslation();
  return (
    <ChatUserBadge
      badge={<Icon icon={BotIcon} size={14} />}
      userColor={userColor}
      title={t(Localization.Frontend.Chat.badgeBot)}
    />
  );
};
