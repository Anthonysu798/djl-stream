import type { FC } from 'react';
import classNames from 'classnames';
import { LiveBadge } from '../LiveBadge/LiveBadge';
import styles from './StreamStatusBadge.module.scss';

export type StreamStatusBadgeProps = {
  isOnline: boolean;
  className?: string;
};

// LiveBadge for use over a stream's thumbnail.
export const StreamStatusBadge: FC<StreamStatusBadgeProps> = ({ isOnline, className }) => (
  <LiveBadge
    online={isOnline}
    onMedia
    className={classNames({ [styles.online]: isOnline }, className)}
  />
);
