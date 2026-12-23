import { FC } from 'react';
import cn from 'classnames';
import { Translation } from '../Translation/Translation';
import { Localization } from '../../../types/localization';
import styles from './LiveBadge.module.scss';

export type LiveBadgeProps = {
  online: boolean;
  // Sits on top of video, where the page's own colors cannot be relied on.
  onMedia?: boolean;
  className?: string;
};

// The one place the ember color appears as a filled label. If this is lit, the
// stream is on air.
export const LiveBadge: FC<LiveBadgeProps> = ({ online, onMedia = false, className }) => (
  <span
    className={cn(styles.badge, online && styles.online, onMedia && styles.onMedia, className)}
    role="status"
  >
    <span className={styles.dot} aria-hidden="true" />
    <Translation
      translationKey={online ? Localization.Common.live : Localization.Common.offline}
      defaultText={online ? 'Live' : 'Offline'}
    />
  </span>
);
