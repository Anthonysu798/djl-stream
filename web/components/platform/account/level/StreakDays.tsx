import { FC, useMemo } from 'react';
import { Tick02Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../../types/localization';
import { intlLocale } from '../../../../utils/format';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { lastDays } from './days';
import styles from './StreakDays.module.scss';

const { Account } = Localization.Platform;

export type StreakDaysProps = {
  // As YYYY-MM-DD.
  claimedDays: string[];
};

// The last 7 days, and on which of them the reward was claimed.
export const StreakDays: FC<StreakDaysProps> = ({ claimedDays }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const names = useMemo(() => {
    const locale = intlLocale(lang);
    return {
      short: new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' }),
      long: new Intl.DateTimeFormat(locale, { weekday: 'long', timeZone: 'UTC' }),
    };
  }, [lang]);
  const days = lastDays(Date.now());

  return (
    <ol className={styles.days}>
      {days.map((day, index) => {
        const date = new Date(day);
        const isClaimed = claimedDays.includes(day);
        const label = t(isClaimed ? Account.dayClaimed : Account.dayMissed, {
          day: names.long.format(date),
        });
        return (
          <li key={day} aria-current={index === days.length - 1 ? 'date' : undefined}>
            <span className={styles.square} data-claimed={isClaimed || undefined}>
              {isClaimed && <Icon icon={Tick02Icon} size={18} />}
            </span>
            <span aria-hidden="true">{names.short.format(date)}</span>
            <span className="visually-hidden">{label}</span>
          </li>
        );
      })}
    </ol>
  );
};
