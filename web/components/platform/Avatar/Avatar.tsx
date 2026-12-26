import { FC, useState } from 'react';
import cn from 'classnames';
import styles from './Avatar.module.scss';

export type AvatarProps = {
  // The name decides the letter and color while there is no picture.
  name: string;
  src?: string;
  size?: number;
  // Draws the ember ring of somebody who is live.
  live?: boolean;
  className?: string;
};

const HUES = 8;

const hueOf = (name: string) =>
  Array.from(name.toLowerCase()).reduce((sum, letter) => sum + letter.codePointAt(0), 0) % HUES;

// Decorative: the name always stands beside it.
export const Avatar: FC<AvatarProps> = ({ name, src, size = 32, live = false, className }) => {
  // A new picture has a new address, and lists can still have the one before.
  const [missing, setMissing] = useState<string>();
  const picture = src === missing ? undefined : src;
  return (
    <span
      className={cn(styles.avatar, live && styles.live, className)}
      data-hue={picture ? undefined : hueOf(name)}
      style={{ width: size, height: size, fontSize: Math.round(size * 0.42) }}
      aria-hidden="true"
    >
      {picture ? (
        <img
          src={picture}
          alt=""
          width={size}
          height={size}
          loading="lazy"
          decoding="async"
          onError={() => setMissing(picture)}
        />
      ) : (
        Array.from(name)[0]?.toUpperCase()
      )}
    </span>
  );
};
