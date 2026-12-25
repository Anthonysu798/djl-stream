import { FC } from 'react';
import cn from 'classnames';
import { ChannelCard } from '../../../../interfaces/platform';
import { StreamCard } from './StreamCard';
import styles from './StreamGrid.module.scss';

export type StreamGridProps = {
  channels: ChannelCard[];
  // Fewer on a phone, for a list that another page shows in full.
  short?: boolean;
  hideCategory?: boolean;
};

export const StreamGrid: FC<StreamGridProps> = ({
  channels,
  short = false,
  hideCategory = false,
}) => (
  <ul className={cn(styles.grid, short && styles.short)}>
    {channels.map(channel => (
      <li key={channel.handle}>
        <StreamCard channel={channel} hideCategory={hideCategory} />
      </li>
    ))}
  </ul>
);

// The shape of the cards while they are loaded.
export const StreamGridSkeleton: FC<{ count?: number }> = ({ count = 8 }) => (
  <div className={cn(styles.grid, styles.skeleton)} aria-hidden="true">
    {Array.from({ length: count }, (_, index) => (
      <div key={index}>
        <span className={styles.picture} />
        <span className={styles.avatar} />
        <span className={styles.line} />
        <span className={styles.line} />
      </div>
    ))}
  </div>
);
