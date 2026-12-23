import { Avatar } from 'antd';
import { FC } from 'react';
import cn from 'classnames';
import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import { Follower } from '../../../../interfaces/follower';
import { isValidUrl } from '../../../../utils/validators';
import { Icon } from '../../Icon/Icon';
import styles from './SingleFollower.module.scss';

export type SingleFollowerProps = {
  follower: Follower;
};

export const SingleFollower: FC<SingleFollowerProps> = ({ follower }) => {
  const initial = (follower.name || follower.username).charAt(0).toUpperCase();

  return (
    <a
      // Comes from the follower's server, so it may be anything.
      href={isValidUrl(follower.link) ? follower.link : undefined}
      target="_blank"
      rel="noreferrer"
      className={cn(styles.follower, 'followers-follower')}
    >
      <Avatar src={follower.image} alt={initial} className={styles.avatar} size={44}>
        {initial}
      </Avatar>
      <span className={styles.text}>
        <span className={styles.username}>
          {follower.name || follower.username.split('@', 2)[0]}
        </span>
        <span className={styles.account}>{follower.username}</span>
      </span>
      <Icon icon={ArrowUpRight01Icon} size={16} className={styles.arrow} />
    </a>
  );
};
