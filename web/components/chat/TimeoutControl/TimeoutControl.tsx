import { FC, useState } from 'react';
import { Button } from 'antd';
import { formatTimeLeft, timeoutEnd, TIMEOUTS, useTimeLeft } from '../../../utils/chatTimeout';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import styles from './TimeoutControl.module.scss';

const copy = Localization.Frontend.Moderation;

export type TimeoutControlProps = {
  // When the current timeout ends by the server's clock. Missing without one.
  timeoutUntil?: string;
  // How many milliseconds that clock is ahead of this one.
  clockSkew: number;
  // Gets the length in minutes, or 0 to end the timeout.
  onChange: (minutes: number) => Promise<unknown>;
};

// Times somebody out, and says for how long they already are.
export const TimeoutControl: FC<TimeoutControlProps> = ({ timeoutUntil, clockSkew, onChange }) => {
  const { t } = useTranslation();
  const left = useTimeLeft(timeoutEnd(timeoutUntil, clockSkew));
  const [saving, setSaving] = useState<number | null>(null);

  const change = async (minutes: number) => {
    setSaving(minutes);
    await onChange(minutes);
    setSaving(null);
  };

  return (
    <div className={styles.control}>
      <span className={styles.label}>
        {left > 0 ? t(copy.timedOutLeft, { time: formatTimeLeft(left) }) : t(copy.timeOut)}
      </span>
      <div className={styles.lengths} role="group" aria-label={t(copy.timeOut)}>
        {TIMEOUTS.map(({ minutes, label }) => (
          <Button
            key={minutes}
            size="small"
            loading={saving === minutes}
            disabled={saving !== null && saving !== minutes}
            onClick={() => change(minutes)}
          >
            {t(label)}
          </Button>
        ))}
        {/* Whatever the clocks say: the server only reports a timeout that runs. */}
        {timeoutUntil && (
          <Button
            size="small"
            type="primary"
            loading={saving === 0}
            disabled={saving !== null && saving !== 0}
            onClick={() => change(0)}
          >
            {t(copy.endTimeout)}
          </Button>
        )}
      </div>
    </div>
  );
};
