import { FC } from 'react';
import cn from 'classnames';
import { LevelSummary } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useNumbers } from '../../useNumbers';
import styles from './LevelProgress.module.scss';

const { Account } = Localization.Platform;

export type LevelProgressProps = {
  level: LevelSummary;
  // For the level page, where it is the main thing.
  large?: boolean;
  className?: string;
};

// How far it is to the next level, in the squares of the logo.
export const LevelProgress: FC<LevelProgressProps> = ({ level, large = false, className }) => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  const { xp, levelStartXp, nextLevelXp } = level;
  const isHighest = nextLevelXp <= levelStartXp;
  const share = isHighest ? 1 : (xp - levelStartXp) / (nextLevelXp - levelStartXp);
  const left = isHighest
    ? t(Account.highestLevel)
    : t(Account.xpToLevel, { xp: exact(nextLevelXp - xp), level: exact(level.level + 1) });

  return (
    <div className={cn(styles.root, large && styles.large, className)}>
      <div
        className={styles.track}
        role="progressbar"
        aria-label={t(Account.level)}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.floor(share * 100)}
        aria-valuetext={left}
      >
        <span className={styles.bar} style={{ inlineSize: `${Math.max(share, 0) * 100}%` }} />
      </div>
      <div className={styles.figures}>
        <span>{left}</span>
        <span className={styles.total}>{t(Account.xp, { xp: exact(xp) })}</span>
      </div>
    </div>
  );
};
