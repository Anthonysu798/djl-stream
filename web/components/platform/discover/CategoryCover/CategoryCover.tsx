import { FC, useMemo } from 'react';
import cn from 'classnames';
import { categoryArt, COLUMNS, ROWS } from './categoryArt';
import styles from './CategoryCover.module.scss';

export type CategoryCoverProps = {
  slug: string;
  // With the lamp off and 16 by 9, for a channel that is not live.
  off?: boolean;
  className?: string;
};

// The room is wider than what is drawn in it.
const WIDE = (ROWS * 16) / 9;

// The picture of a category, 3 by 4. Decorative: the name always stands beside it.
export const CategoryCover: FC<CategoryCoverProps> = ({ slug, off = false, className }) => {
  const { hue, paths } = useMemo(() => categoryArt(slug, !off), [slug, off]);
  return (
    <svg
      className={cn(styles.cover, off && styles.off, className)}
      data-hue={hue}
      viewBox={off ? `${(COLUMNS - WIDE) / 2} 4 ${WIDE} ${ROWS}` : `0 0 ${COLUMNS} ${ROWS}`}
      shapeRendering="crispEdges"
      aria-hidden="true"
      focusable="false"
    >
      {paths.map(({ tone, d }) => (
        <path key={tone} data-tone={tone} d={d} />
      ))}
    </svg>
  );
};
