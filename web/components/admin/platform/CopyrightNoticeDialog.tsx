import { FC, ReactNode, useCallback, useEffect, useRef, useState } from 'react';
import { Alert, Button, Checkbox, Input, Modal } from 'antd';
import { CopyrightNoticeDetails } from '../../../interfaces/platform';
import { platformApi, PlatformApiError } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { formatDateOnly } from '../../../utils/format';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { Loader } from '../../ui/Loader/Loader';
import { confirmAction } from '../data/confirmAction';
import { DialogField } from '../data/DialogField';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { LetterText } from './LetterText';
import { noticeSignedOut, usePlatformRequest } from './usePlatformRequest';
import styles from './copyright.module.scss';
import platform from './platform.module.scss';

const { Operator, Safety } = Localization.Platform;
const { Copyright } = Safety;
const { Data } = Localization.Admin;

// The limit of the server, see services/copyright/form.go.
const MAX_REASON = 1000;

// What the operator is doing with the notice.
type Step = 'read' | 'forward' | 'refuse';

export type CopyrightNoticeDialogProps = {
  id: string;
  onClose: () => void;
  onChanged: () => void;
};

// A whole notice, and what can be done with it. Everything that is sent is shown
// before, because nobody can take it back.
export const CopyrightNoticeDialog: FC<CopyrightNoticeDialogProps> = ({
  id,
  onClose,
  onChanged,
}) => {
  useReturnFocus();
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const [details, setDetails] = useState<CopyrightNoticeDetails>();
  const [failed, setFailed] = useState(false);
  const [step, setStep] = useState<Step>('read');
  const [reason, setReason] = useState('');
  const [isSpam, setIsSpam] = useState(false);
  const [problem, setProblem] = useState('');
  // The button that waits for an answer.
  const [busy, setBusy] = useState('');
  // What is left to do when only a part of something worked.
  const [left, setLeft] = useState('');

  const load = useCallback(async () => {
    setFailed(false);
    try {
      setDetails(await platformApi.getCopyrightNotice(id));
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, [id]);

  useEffect(() => {
    load();
  }, [load]);

  // The button that led to the next step, or that sent something, is gone then. The
  // focus goes to the title, which says where one is. A field takes it by itself.
  const heading = useRef<HTMLSpanElement>(null);
  const shown = useRef<Step>(null);
  useEffect(() => {
    if (!details) return;
    const isNewStep = shown.current !== null && shown.current !== step;
    const isLost = shown.current !== null && document.activeElement === document.body;
    shown.current = step;
    if ((isNewStep && step !== 'refuse') || isLost) heading.current?.focus();
  }, [details, step]);
  const titleOf = (text: string) => (
    <span ref={heading} tabIndex={-1} className={styles.title}>
      {text}
    </span>
  );

  // Does something and shows the notice as it is then.
  const change = async (
    button: string,
    action: () => Promise<CopyrightNoticeDetails>,
    done: string,
  ) => {
    if (busy) return false;
    setBusy(button);
    setLeft('');
    let isUnfinished = false;
    const worked = await run(async () => {
      try {
        setDetails(await action());
        setStep('read');
      } catch (error) {
        if (error instanceof PlatformApiError && error.code === 'unfinished') {
          isUnfinished = true;
          setLeft(error.message);
        }
        throw error;
      }
    }, done);
    if (isUnfinished) {
      await load();
      setStep('read');
    }
    setBusy('');
    if (worked || isUnfinished) onChanged();
    return worked;
  };

  const forward = (byHand: boolean) =>
    change(
      byHand ? 'hand' : 'send',
      () => platformApi.forwardCopyrightNotice(id, { byHand }),
      t(Copyright.forwardDone),
    );

  const tell = (byHand: boolean) =>
    change(
      byHand ? 'hand' : 'send',
      () => platformApi.tellCopyrightClaimant(id, { byHand }),
      t(Copyright.tellDone),
    );

  const refuse = () => {
    if (!reason.trim()) {
      setProblem(t(Copyright.reasonMissing));
      return;
    }
    change(
      'send',
      () => platformApi.refuseCopyrightNotice(id, { reason, tellClaimant: !isSpam }),
      t(Copyright.refuseDone),
    );
  };

  const goToCourt = () =>
    confirmAction({
      title: t(Copyright.courtTitle),
      content: t(Copyright.courtBody),
      okText: t(Copyright.courtKeep),
      cancelText: t(Data.cancel),
      onOk: () =>
        change('court', () => platformApi.keepCopyrightNoticeForCourt(id), t(Copyright.courtDone)),
    });

  if (!details) {
    return (
      <Modal open centered width={680} title={t(Copyright.title)} onCancel={onClose} footer={null}>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <div className={platform.loading}>
            <Loader />
          </div>
        )}
      </Modal>
    );
  }

  const { notice, owner, ownerLetter, claimantLetter, emailEnabled, mailProblem } = details;
  const isNew = notice.state === 'new';

  // Who the notice can go to, or why it can't go to anybody.
  const ownerFacts = (): ReactNode => {
    if (!owner) {
      return t(notice.channel === 'main' ? Copyright.ownerYou : Copyright.ownerUnknown);
    }
    return (
      <>
        {owner.accountId ? (
          <a href={`/admin/platform/accounts/?id=${encodeURIComponent(owner.accountId)}`}>
            {owner.username}
          </a>
        ) : (
          owner.username
        )}
        <span className={styles.aside}>
          {owner.accountId
            ? t(Copyright.ownerSince, { date: formatDateOnly(owner.signedUpAt) })
            : t(Copyright.ownerGone)}
        </span>
      </>
    );
  };

  const handled = (): string[] => {
    const date = notice.handledAt && formatDateOnly(notice.handledAt);
    return [
      notice.state === 'forwarded' && t(Copyright.forwardedOn, { date }),
      notice.state === 'refused' && t(Copyright.refusedOn, { date, reason: details.reason }),
      notice.toldAt && t(Copyright.toldOn, { date: formatDateOnly(notice.toldAt) }),
      notice.courtAt && t(Copyright.courtOn, { date: formatDateOnly(notice.courtAt) }),
    ].filter(Boolean);
  };

  // Sending by hand is always possible: the mail server can fail for one address.
  const sendButtons = (send: (byHand: boolean) => void, label: string, canSend: boolean) => (
    <>
      <Button
        type={canSend ? 'default' : 'primary'}
        loading={busy === 'hand'}
        onClick={() => send(true)}
      >
        {t(Copyright.byHand)}
      </Button>
      {canSend && (
        <Button type="primary" loading={busy === 'send'} onClick={() => send(false)}>
          {label}
        </Button>
      )}
    </>
  );

  if (step === 'forward' && ownerLetter) {
    const canSend = emailEnabled && Boolean(ownerLetter.to);
    return (
      <Modal
        open
        centered
        width={680}
        title={titleOf(t(Copyright.forwardTitle))}
        onCancel={onClose}
        footer={
          <div className={styles.footer}>
            <Button onClick={() => setStep('read')}>{t(Copyright.back)}</Button>
            {sendButtons(forward, t(Copyright.forward), canSend)}
          </div>
        }
      >
        <p className={platform.lead}>{t(Copyright.forwardBody)}</p>
        {!emailEnabled && <Alert type="warning" showIcon title={t(Copyright.noMail)} />}
        <LetterText letter={ownerLetter} />
      </Modal>
    );
  }

  if (step === 'refuse') {
    const isSent = emailEnabled && Boolean(notice.claimantEmail) && !isSpam;
    return (
      <Modal
        open
        centered
        width={560}
        title={titleOf(t(Copyright.cantForward))}
        onCancel={onClose}
        footer={
          <div className={styles.footer}>
            <Button onClick={() => setStep('read')}>{t(Copyright.back)}</Button>
            <Button type="primary" loading={busy === 'send'} onClick={refuse}>
              {t(isSent ? Copyright.tell : Data.done)}
            </Button>
          </div>
        }
      >
        <p className={platform.lead}>{t(Copyright.refuseBody)}</p>
        <DialogField
          id="refuse-reason"
          label={t(Copyright.reason)}
          hint={t(Copyright.reasonHint)}
          error={problem}
        >
          <Input.TextArea
            autoFocus
            id="refuse-reason"
            value={reason}
            maxLength={MAX_REASON}
            rows={4}
            status={problem ? 'error' : undefined}
            aria-describedby="refuse-reason-error"
            onChange={event => {
              setReason(event.target.value);
              setProblem('');
            }}
          />
        </DialogField>
        {/* A court can ask for this one. */}
        {!notice.courtAt && (
          <>
            <Checkbox
              checked={isSpam}
              aria-describedby="refuse-spam"
              onChange={event => setIsSpam(event.target.checked)}
            >
              {t(Copyright.spam)}
            </Checkbox>
            <p id="refuse-spam" className={styles.spam}>
              {t(Copyright.spamHint)}
            </p>
          </>
        )}
      </Modal>
    );
  }

  return (
    <Modal
      open
      centered
      width={680}
      title={titleOf(t(Copyright.noticeTitle, { reference: notice.reference }))}
      onCancel={onClose}
      footer={
        <div className={styles.footer}>
          {!notice.courtAt && (
            <Button type="text" className={styles.court} onClick={goToCourt}>
              {t(Copyright.court)}
            </Button>
          )}
          {isNew && <Button onClick={() => setStep('refuse')}>{t(Copyright.cantForward)}</Button>}
          {isNew && ownerLetter && (
            <Button type="primary" onClick={() => setStep('forward')}>
              {t(Copyright.forward)}
            </Button>
          )}
          {claimantLetter &&
            sendButtons(tell, t(Copyright.tell), emailEnabled && Boolean(claimantLetter.to))}
        </div>
      }
    >
      {left && <Alert type="warning" showIcon title={t(Copyright.unfinished)} description={left} />}
      {/* It may not have arrived, and then the operator has to send it. */}
      {left && !isNew && ownerLetter && (
        <>
          <h3 className={styles.heading}>{t(Copyright.forwardTitle)}</h3>
          <LetterText letter={ownerLetter} />
        </>
      )}
      {handled().length > 0 && (
        <div className={styles.handled}>
          {handled().map(line => (
            <p key={line}>{line}</p>
          ))}
        </div>
      )}
      {claimantLetter && (
        <>
          <Alert
            type="warning"
            showIcon
            title={t(Copyright.tellTitle)}
            description={
              (mailProblem && t(Copyright.mailProblem, { problem: mailProblem })) ||
              t(emailEnabled ? Copyright.tellBody : Copyright.noMail)
            }
          />
          <LetterText letter={claimantLetter} />
          <h3 className={styles.heading}>{t(Copyright.wholeNotice)}</h3>
        </>
      )}
      {details.isNewerAccount && isNew && (
        <Alert type="warning" showIcon title={t(Copyright.ownerNewer)} />
      )}
      <dl className={styles.facts}>
        <dt>{t(Copyright.received)}</dt>
        <dd>
          {notice.source === 'form'
            ? formatWhen(notice.receivedAt)
            : formatDateOnly(notice.receivedAt)}
        </dd>
        <dt>{t(Copyright.sender)}</dt>
        <dd>
          {notice.claimant}
          {notice.claimantEmail && <span className={styles.aside}>{notice.claimantEmail}</span>}
        </dd>
        <dt>{t(Operator.channel)}</dt>
        <dd>
          <a
            href={`/${encodeURIComponent(notice.channel)}/`}
            target="_blank"
            rel="noopener noreferrer"
          >
            {notice.channel}
          </a>
        </dd>
        <dt>{t(Copyright.owner)}</dt>
        <dd>{ownerFacts()}</dd>
        <dt>{t(Safety.keptUntil)}</dt>
        <dd>{formatDateOnly(notice.keepUntil)}</dd>
      </dl>
      {/* That of spam is gone. The rest scrolls, so the keyboard has to get there. */}
      {details.text && (
        <div
          className={styles.text}
          dir="auto"
          role="group"
          aria-label={t(Copyright.wholeNotice)}
          // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
          tabIndex={0}
        >
          {details.text}
        </div>
      )}
      {isNew && <p className={styles.check}>{t(Copyright.check)}</p>}
    </Modal>
  );
};
