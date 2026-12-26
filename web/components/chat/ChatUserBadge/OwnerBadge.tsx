import { FC } from 'react';
import { CrownIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { ChatUserBadge } from './ChatUserBadge';

export type OwnerBadgeProps = {
  userColor: number;
};

// Marks the person whose channel this is.
export const OwnerBadge: FC<OwnerBadgeProps> = ({ userColor }) => {
  const { t } = useTranslation();
  return (
    <ChatUserBadge
      badge={<Icon icon={CrownIcon} size={14} />}
      userColor={userColor}
      title={t(Localization.Platform.Channel.badgeOwner)}
    />
  );
};
