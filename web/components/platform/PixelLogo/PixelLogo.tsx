import { FC } from 'react';
import cn from 'classnames';
import styles from './PixelLogo.module.scss';

export type PixelLogoProps = {
  // Height of the mark in pixels. Multiples of 7 keep its squares sharp.
  height?: number;
  // Sets "Stream" beside the mark, which itself reads "DJL".
  withName?: boolean;
  className?: string;
};

const COLUMNS = 17;
const ROWS = 7;

// "DJL" in square pixels, one path. It stays still on purpose.
const PIXELS =
  'M0 0h4v1h-4zM0 1h5v1h-5zM0 2h2v1h-2zM3 2h2v1h-2zM0 3h2v1h-2zM3 3h2v1h-2zM0 4h2v1h-2zM3 4h2v1h-2zM0 5h5v1h-5zM0 6h4v1h-4zM9 0h2v1h-2zM9 1h2v1h-2zM9 2h2v1h-2zM9 3h2v1h-2zM6 4h2v1h-2zM9 4h2v1h-2zM6 5h5v1h-5zM7 6h3v1h-3zM12 0h2v1h-2zM12 1h2v1h-2zM12 2h2v1h-2zM12 3h2v1h-2zM12 4h2v1h-2zM12 5h5v1h-5zM12 6h5v1h-5z';

export const PixelLogo: FC<PixelLogoProps> = ({ height = 21, withName = false, className }) => (
  <span className={cn(styles.root, className)} role="img" aria-label="DJL Stream" dir="ltr">
    <svg
      width={(height / ROWS) * COLUMNS}
      height={height}
      viewBox={`0 0 ${COLUMNS} ${ROWS}`}
      shapeRendering="crispEdges"
      aria-hidden="true"
    >
      <path d={PIXELS} fill="currentColor" />
    </svg>
    {withName && (
      <span className={styles.name} aria-hidden="true">
        Stream
      </span>
    )}
  </span>
);
