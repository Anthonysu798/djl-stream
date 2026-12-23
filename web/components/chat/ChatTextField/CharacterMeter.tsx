import { FC } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import styles from './ChatTextField.module.scss';

const RADIUS = 9;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;
const SHOW_FROM = 0.8;

export type CharacterMeterProps = {
  count: number;
  limit: number;
};

// Appears for the last fifth of the limit: a ring that fills and the number of
// characters left, negative once the message is too long to send.
export const CharacterMeter: FC<CharacterMeterProps> = ({ count, limit }) => {
  const { t } = useTranslation();
  if (count < limit * SHOW_FROM) return null;

  const left = limit - count;
  const state = (left < 0 && 'over') || (left <= 20 && 'near') || 'far';
  const label =
    left < 0
      ? t(Localization.Frontend.Chat.charactersOver, { count: -left })
      : t(Localization.Frontend.Chat.charactersLeft, { count: left });

  return (
    <span className={styles.meter} data-state={state} role="status" aria-label={label}>
      <span className={styles.meterCount}>{left}</span>
      <svg width="22" height="22" viewBox="0 0 22 22" aria-hidden="true">
        <circle className={styles.meterTrack} cx="11" cy="11" r={RADIUS} />
        <circle
          className={styles.meterFill}
          cx="11"
          cy="11"
          r={RADIUS}
          strokeDasharray={CIRCUMFERENCE}
          strokeDashoffset={CIRCUMFERENCE * (1 - Math.min(1, count / limit))}
        />
      </svg>
    </span>
  );
};
