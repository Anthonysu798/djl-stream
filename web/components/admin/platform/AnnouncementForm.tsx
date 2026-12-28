import { FC, useId, useState } from 'react';
import { Button, Input, Switch } from 'antd';
import { AnnouncementList } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { useTranslation } from '../../../utils/useTranslation';
import { confirmAction } from '../data/confirmAction';
import { Field } from '../ui/Field';
import { PaceInput } from './PaceInput';
import { MOST_PER_DAY, MOST_PER_HOUR, useSpanOfEmails } from './useSpanOfEmails';
import { usePlatformRequest } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Announcements, Data } = Localization.Admin;
const { Operator } = Localization.Platform;

// The limits of the server, see services/announcements/service.go.
const MAX_SUBJECT = 150;
const MAX_BODY = 10_000;

// Half of what the free plan of Resend allows on a day.
const USUAL_PACE = { perHour: 60, perDay: 50 };

export type AnnouncementFormProps = {
  audience: AnnouncementList['audience'];
  onStarted: () => void;
};

// Writes to everybody: first the text, then a test of exactly that text, and
// then a question with the number of people.
export const AnnouncementForm: FC<AnnouncementFormProps> = ({ audience, onStarted }) => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const spanOf = useSpanOfEmails();
  const id = useId();
  const [subject, setSubject] = useState('');
  const [body, setBody] = useState('');
  // The terms promise it to everybody.
  const [includeSuspended, setIncludeSuspended] = useState(true);
  const [pace, setPace] = useState(USUAL_PACE);
  const [to, setTo] = useState('');
  const [testing, setTesting] = useState(false);
  // The text that was sent as a test.
  const [tested, setTested] = useState('');

  const text = JSON.stringify([subject.trim(), body.trim()]);
  const isWritten = Boolean(subject.trim() && body.trim());
  const isTested = isWritten && tested === text;
  const people = audience.active + (includeSuspended ? audience.suspended : 0);
  useUnsavedChanges(Boolean(subject || body));

  const sendTest = async () => {
    if (!to || !isWritten || testing) return;
    setTesting(true);
    const worked = await run(
      () => platformApi.testAnnouncement({ to, subject, body }),
      t(Operator.testSent),
    );
    if (worked) setTested(text);
    setTesting(false);
  };

  const send = () =>
    confirmAction({
      title: t(Announcements.confirmTitle, { count: people }),
      content: (
        <>
          <p>{t(Announcements.confirmBody, { subject: subject.trim() })}</p>
          <p>{t(Announcements.recipients, { count: people, time: spanOf(people, pace) })}</p>
        </>
      ),
      okText: t(Announcements.send),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        const worked = await run(
          () => platformApi.startAnnouncement({ subject, body, includeSuspended, ...pace }),
          t(Announcements.started),
        );
        if (worked) onStarted();
        return worked;
      },
    });

  const summary = () => {
    if (people === 0) return t(Announcements.nobody);
    return t(Announcements.recipients, { count: people, time: spanOf(people, pace) });
  };

  return (
    <>
      <Field label={t(Announcements.subject)} htmlFor={`${id}-subject`}>
        <Input
          id={`${id}-subject`}
          value={subject}
          maxLength={MAX_SUBJECT}
          autoComplete="off"
          onChange={event => setSubject(event.target.value)}
        />
      </Field>
      <Field
        stacked
        label={t(Announcements.body)}
        tip={t(Announcements.bodyHint)}
        htmlFor={`${id}-body`}
      >
        <Input.TextArea
          id={`${id}-body`}
          value={body}
          maxLength={MAX_BODY}
          autoSize={{ minRows: 8, maxRows: 24 }}
          onChange={event => setBody(event.target.value)}
        />
      </Field>
      {audience.suspended > 0 && (
        <Field
          compact
          label={t(Announcements.suspended)}
          tip={t(Announcements.suspendedHint)}
          labelId={`${id}-suspended`}
        >
          <Switch
            checked={includeSuspended}
            aria-labelledby={`${id}-suspended`}
            onChange={setIncludeSuspended}
          />
        </Field>
      )}
      <Field
        label={t(Announcements.perDay)}
        tip={t(Announcements.perDayHint)}
        htmlFor={`${id}-day`}
      >
        <PaceInput
          id={`${id}-day`}
          max={MOST_PER_DAY}
          value={pace.perDay}
          onChange={perDay => setPace({ ...pace, perDay })}
        />
      </Field>
      <Field label={t(Announcements.perHour)} htmlFor={`${id}-hour`}>
        <PaceInput
          id={`${id}-hour`}
          max={MOST_PER_HOUR}
          value={pace.perHour}
          onChange={perHour => setPace({ ...pace, perHour })}
        />
      </Field>
      <Field label={t(Operator.testTo)} htmlFor={`${id}-to`}>
        <form
          className={styles.test}
          onSubmit={event => {
            event.preventDefault();
            sendTest();
          }}
        >
          <Input
            id={`${id}-to`}
            type="email"
            value={to}
            autoComplete="email"
            onChange={event => setTo(event.target.value.trim())}
          />
          <Button htmlType="submit" loading={testing} disabled={!to || !isWritten}>
            {t(Operator.sendTest)}
          </Button>
        </form>
      </Field>
      <div className={styles.sendRow}>
        <div className={styles.summary}>
          <p>{summary()}</p>
          {audience.unconfirmed > 0 && (
            <p>{t(Announcements.unreachable, { count: audience.unconfirmed })}</p>
          )}
          {isWritten && !isTested && <p id={`${id}-first`}>{t(Announcements.testFirst)}</p>}
        </div>
        <Button
          type="primary"
          disabled={!isTested || people === 0}
          aria-describedby={isWritten && !isTested ? `${id}-first` : undefined}
          onClick={send}
        >
          {t(Announcements.send)}
        </Button>
      </div>
    </>
  );
};
