import { FC } from 'react';
import cn from 'classnames';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { useNumbers } from '../useNumbers';
import styles from './LevelBadge.module.scss';

export type LevelBadgeProps = {
  level: number;
  // For the level page.
  large?: boolean;
  className?: string;
};

// The levels at which the badge changes. A high level stands out in a chat
// without a color for each.
export const BADGE_STEPS = [1, 20, 40, 60, 80];

const tierOf = (level: number) =>
  Math.max(
    0,
    BADGE_STEPS.findLastIndex(step => level >= step),
  );

export const LevelBadge: FC<LevelBadgeProps> = ({ level, large = false, className }) => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  const label = t(Localization.Platform.Shell.level, { level: exact(level) });
  return (
    <span
      className={cn(styles.badge, large && styles.large, className)}
      data-tier={tierOf(level)}
      title={label}
    >
      <span aria-hidden="true">{exact(level)}</span>
      <span className="visually-hidden">{label}</span>
    </span>
  );
};
