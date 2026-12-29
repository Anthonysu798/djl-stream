import { FC, useState } from 'react';
import { Button, Progress } from 'antd';
import { Announcement } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { formatWhen } from '../data/formatWhen';
import { Pill } from '../data/Pill';
import { Disclosure } from '../ui/Disclosure';
import { PaceInput } from './PaceInput';
import { MOST_PER_DAY, MOST_PER_HOUR } from './useSpanOfEmails';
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
  const { id, subject, state, problem, pausedUntil, waiting, sent, failed, unsure, failures } =
    announcement;
  const total = waiting + sent + failed + unsure;
  const [pace, setPace] = useState({
    perHour: announcement.perHour,
    perDay: announcement.perDay,
  });

  const change = async (action: () => Promise<unknown>, done: string) => {
    setBusy(true);
    await run(action, done);
    await onChanged();
    setBusy(false);
  };
  const resume = () =>
    change(() => platformApi.resumeAnnouncement(id, pace), t(Announcements.started));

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
    if (isBlocked || announcement.isOver || (state === 'done' && failed === 0)) return null;
    return (
      <span className={styles.resume}>
        <label htmlFor={`${id}-day`}>{t(Announcements.perDay)}</label>
        <PaceInput
          id={`${id}-day`}
          max={MOST_PER_DAY}
          value={pace.perDay}
          onChange={perDay => setPace({ ...pace, perDay })}
        />
        <label htmlFor={`${id}-hour`}>{t(Announcements.perHour)}</label>
        <PaceInput
          id={`${id}-hour`}
          max={MOST_PER_HOUR}
          value={pace.perHour}
          onChange={perHour => setPace({ ...pace, perHour })}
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
      {pausedUntil && (
        <p className={styles.counts} role="status">
          {t(Announcements.paused, { time: formatWhen(pausedUntil) })}
        </p>
      )}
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
                <strong>
                  <bdi>{username}</bdi>
                </strong>{' '}
                <bdi>{reason}</bdi>
              </li>
            ))}
          </ul>
        </Disclosure>
      )}
    </li>
  );
};
