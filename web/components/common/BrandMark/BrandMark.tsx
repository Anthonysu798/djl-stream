import { FC } from 'react';
import { PixelLogo } from '../../platform/PixelLogo/PixelLogo';

export type BrandMarkProps = {
  // About how wide the mark is, in pixels. It snaps to whole squares, so that
  // they stay sharp.
  size?: number;
  // Sets "Stream" beside the mark. The mark itself already reads "DJL".
  withName?: boolean;
  className?: string;
};

const COLUMNS = 17;
const ROWS = 7;

// The logo for places that have a width to fill, like the top of the admin.
export const BrandMark: FC<BrandMarkProps> = ({ size = 34, withName = false, className }) => (
  <PixelLogo
    height={Math.max(1, Math.round(size / COLUMNS)) * ROWS}
    withName={withName}
    className={className}
  />
);
