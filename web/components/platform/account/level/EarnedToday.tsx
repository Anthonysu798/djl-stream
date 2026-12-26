import { FC } from 'react';
import { XpSource } from '../../../../interfaces/platform';
import { Localization, LocalizationKey } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useNumbers } from '../../useNumbers';
import styles from './EarnedToday.module.scss';

const { Account } = Localization.Platform;

const SOURCES: Record<XpSource['source'], { name: LocalizationKey; how: LocalizationKey }> = {
  watch: { name: Account.watch, how: Account.watchHow },
  chat: { name: Account.chat, how: Account.chatHow },
  follow: { name: Account.follow, how: Account.followHow },
  stream: { name: Account.stream, how: Account.streamHow },
  daily: { name: Account.dailyReward, how: Account.dailyHow },
};

// What each kind of activity gives, and how much of it is left for today.
export const EarnedToday: FC<{ today: XpSource[] }> = ({ today }) => {
  const { t } = useTranslation();
  const { exact } = useNumbers();
  return (
    <ul className={styles.list}>
      {today
        .filter(({ source }) => SOURCES[source])
        .map(({ source, xp, limit }) => {
          const amount = t(Account.xpOfLimit, { xp: exact(xp), limit: exact(limit) });
          return (
            <li key={source}>
              <div className={styles.what}>
                <span className={styles.name}>{t(SOURCES[source].name)}</span>
                <span className={styles.how}>{t(SOURCES[source].how)}</span>
              </div>
              <div className={styles.amount}>
                <span className={styles.track} aria-hidden="true">
                  <span style={{ inlineSize: `${Math.min(1, xp / limit) * 100}%` }} />
                </span>
                <span className={styles.figures}>{amount}</span>
              </div>
            </li>
          );
        })}
    </ul>
  );
};
