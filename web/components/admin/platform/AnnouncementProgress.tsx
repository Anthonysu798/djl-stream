import { FC, useState } from 'react';
import { Button, InputNumber, Progress } from 'antd';
import { Announcement } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { formatWhen } from '../data/formatWhen';
import { Pill } from '../data/Pill';
import { Disclosure } from '../ui/Disclosure';
import { MOST_PER_HOUR } from './useSpanOfEmails';
import { usePlatformRequest } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Announcements } = Localization.Admin;

const STATES = {
  sending: { label: Announcements.stateSending, tone: 'neutral' },
  stopped: { label: Announcements.stateStopped, tone: 'warning' },
  done: { label: Announcements.stateDone, tone: 'ok' },
} as const;

export type AnnouncementProgressProps = {
  announcement: Announcement;
  // Another one is being sent, and only one can be.
  isBlocked: boolean;
  onChanged: () => Promise<void>;
};

// One email to everybody, and how far it is.
export const AnnouncementProgress: FC<AnnouncementProgressProps> = ({
  announcement,
  isBlocked,
  onChanged,
}) => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const [busy, setBusy] = useState(false);
  const { id, subject, state, problem, perHour, waiting, sent, failed, unsure, failures } =
    announcement;
  const total = waiting + sent + failed + unsure;
  const [pace, setPace] = useState(perHour);

  const change = async (action: () => Promise<unknown>, done: string) => {
    setBusy(true);
    await run(action, done);
    await onChanged();
    setBusy(false);
  };
  const resume = () =>
    change(() => platformApi.resumeAnnouncement(id, { perHour: pace }), t(Announcements.started));

  const action = () => {
    if (state === 'sending') {
      return (
        <Button
          danger
          loading={busy}
          onClick={() => change(() => platformApi.stopAnnouncement(id), t(Announcements.stopDone))}
        >
          {t(Announcements.stop)}
        </Button>
      );
    }
    if (isBlocked || (state === 'done' && failed === 0)) return null;
    return (
      <span className={styles.resume}>
        <label htmlFor={`${id}-pace`}>{t(Announcements.perHour)}</label>
        <InputNumber
          id={`${id}-pace`}
          min={1}
          max={MOST_PER_HOUR}
          precision={0}
          value={pace}
          onChange={value => setPace(value ?? perHour)}
        />
        <Button loading={busy} onClick={resume}>
          {t(state === 'done' ? Announcements.tryAgain : Announcements.goOn)}
        </Button>
      </span>
    );
  };

  return (
    <li className={styles.announcement}>
      <div className={styles.announcementHead}>
        <span className={styles.stack}>
          <strong dir="auto">{subject}</strong>
          <span>{formatWhen(announcement.createdAt)}</span>
        </span>
        <Pill tone={STATES[state].tone}>{t(STATES[state].label)}</Pill>
        {action()}
      </div>
      {state !== 'done' && (
        <Progress
          percent={total ? Math.floor(((total - waiting) / total) * 100) : 100}
          showInfo={false}
          size="small"
          status="normal"
          aria-label={subject}
        />
      )}
      <p className={styles.counts}>
        <span>{t(Announcements.progress, { sent, total })}</span>
        {failed > 0 && <span>{t(Announcements.failed, { count: failed })}</span>}
        {unsure > 0 && <span>{t(Announcements.unsure, { count: unsure })}</span>}
      </p>
      {state === 'stopped' && problem && (
        <p className={styles.problem} role="status">
          {t(Announcements.stoppedBecause, { reason: problem })}
        </p>
      )}
      {failures.length > 0 && (
        <Disclosure plain title={t(Announcements.failures)}>
          <ul className={styles.failures}>
            {failures.map(({ username, reason }) => (
              <li key={username}>
                <strong>{username}</strong> {reason}
              </li>
            ))}
          </ul>
        </Disclosure>
      )}
    </li>
  );
};
