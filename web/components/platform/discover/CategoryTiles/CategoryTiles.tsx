import { FC } from 'react';
import cn from 'classnames';
import { Category } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { CategoryLink } from '../../links';
import { useCategoryName } from '../../useCategoryName';
import { useNumbers } from '../../useNumbers';
import { CategoryCover } from '../CategoryCover/CategoryCover';
import styles from './CategoryTiles.module.scss';

const { Shell } = Localization.Platform;

export type CategoryTilesProps = {
  categories: Category[];
  // One line that scrolls sideways where it doesn't fit.
  row?: boolean;
};

export const CategoryTiles: FC<CategoryTilesProps> = ({ categories, row = false }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const categoryName = useCategoryName();
  return (
    <ul className={cn(styles.tiles, row && styles.row)}>
      {categories.map(category => (
        <li key={category.slug}>
          <CategoryLink slug={category.slug} className={styles.tile}>
            <CategoryCover slug={category.slug} />
            <span className={styles.name}>{categoryName(category)}</span>
            {category.viewers > 0 && (
              <span className={styles.viewers}>
                {t(category.viewers === 1 ? Shell.viewers_one : Shell.viewers, {
                  count: numbers.short(category.viewers),
                })}
              </span>
            )}
          </CategoryLink>
        </li>
      ))}
    </ul>
  );
};

export const CategoryTilesSkeleton: FC<{ count?: number; row?: boolean }> = ({
  count = 8,
  row = false,
}) => (
  <div className={cn(styles.tiles, row && styles.row)} aria-hidden="true">
    {Array.from({ length: count }, (_, index) => (
      <span key={index} className={styles.blank} />
    ))}
  </div>
);
