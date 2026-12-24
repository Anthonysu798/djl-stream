import { FC } from 'react';
import cn from 'classnames';
import styles from './BrandMark.module.scss';

export type BrandMarkProps = {
  // Width of the mark in pixels. The height follows from its proportions.
  size?: number;
  // Sets "Stream" beside the mark. The mark itself already reads "DJL".
  withName?: boolean;
  className?: string;
};

const ASPECT_RATIO = 625 / 800;

export const BrandMark: FC<BrandMarkProps> = ({ size = 34, withName = false, className }) => {
  const height = Math.round(size * ASPECT_RATIO);

  return (
    <span className={cn(styles.root, className)} role="img" aria-label="DJL Stream" dir="ltr">
      {/* Both versions are in the markup and CSS shows one, so switching the
          admin theme never waits on an image request. */}
      <img
        src="/img/djl-mark-on-dark.png"
        alt=""
        width={size}
        height={height}
        className={styles.onDark}
      />
      <img
        src="/img/djl-mark-on-light.png"
        alt=""
        width={size}
        height={height}
        className={styles.onLight}
      />
      {withName && (
        <span className={styles.name} aria-hidden="true">
          Stream
        </span>
      )}
    </span>
  );
};
