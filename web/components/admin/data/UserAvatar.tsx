import { CSSProperties, FC, useState } from 'react';
import cn from 'classnames';
import styles from './UserAvatar.module.scss';

export type UserAvatarProps = {
  name: string;
  // The user's chat color, 0 to 7.
  color?: number;
  // A picture from another server. Falls back to the initial when it is
  // missing or does not load.
  image?: string;
  size?: 'sm' | 'md' | 'lg';
  className?: string;
};

export const UserAvatar: FC<UserAvatarProps> = ({ name, color, image, size = 'sm', className }) => {
  const [failed, setFailed] = useState<string>();
  const [initial = '?'] = [...name.trim().replace(/^@/, '')];

  return (
    <span
      className={cn(styles.avatar, styles[size], className)}
      style={
        color === undefined || color === null
          ? undefined
          : ({ '--author': `var(--theme-color-users-${color})` } as CSSProperties)
      }
      aria-hidden="true"
    >
      {image && failed !== image ? (
        <img src={image} alt="" loading="lazy" onError={() => setFailed(image)} />
      ) : (
        initial.toUpperCase()
      )}
    </span>
  );
};
