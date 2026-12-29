import { FC, useId, useRef, useState } from 'react';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { messageText } from '../../../utils/messageText';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Modal } from '../../ui/Modal/Modal';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { errorKey } from '../errors';
import { Field } from '../Field/Field';
import { useSession } from '../session';
import styles from './ReportDialog.module.scss';

const { Channel, Errors, Shell } = Localization.Platform;

type Reason = keyof typeof Channel.Reasons;

const REASONS = Object.keys(Channel.Reasons) as Reason[];
const MOST_DETAILS = 1000;

export type ReportDialogProps = {
  // The channel, and its name or that of who wrote the message.
  handle: string;
  name: string;
  // A message in the chat of the channel, if it is about that.
  message?: ChatMessage;
  open: boolean;
  onClose: () => void;
};

// Tells the operator what is wrong with a channel, or with a message.
export const ReportDialog: FC<ReportDialogProps> = ({ handle, name, message, open, onClose }) => {
  const { t } = useTranslation();
  const { account } = useSession();
  const { toast } = useToastStack();
  const group = useId();
  const reasons = useRef<HTMLFieldSetElement>(null);
  const [isMissing, setIsMissing] = useState(false);
  const [reason, setReason] = useState<Reason>();
  const [details, setDetails] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();

  const close = () => {
    setReason(undefined);
    setDetails('');
    setError(undefined);
    setIsMissing(false);
    onClose();
  };

  const send = async () => {
    if (!reason) {
      setIsMissing(true);
      reasons.current.querySelector('input').focus();
      return;
    }
    setBusy(true);
    setError(undefined);
    try {
      await platformApi.reportChannel(handle, {
        reason,
        details: details.trim() || undefined,
        messageId: message?.id,
      });
      toast({ type: 'success', title: t(Channel.reportSent) });
      close();
    } catch (failure) {
      setError(failure);
    }
    setBusy(false);
  };

  return (
    <Modal
      open={open}
      title={t(message ? Channel.reportMessageTitle : Channel.reportTitle, { name })}
      width="440px"
      handleCancel={close}
      footer={
        <>
          <Button onClick={close}>{t(Localization.Common.cancel)}</Button>
          {account ? (
            <Button variant="primary" busy={busy} onClick={send}>
              {t(Channel.reportSend)}
            </Button>
          ) : (
            <Button variant="primary" href={withNext('/signin', `/${handle}`)}>
              {t(Shell.signIn)}
            </Button>
          )}
        </>
      }
    >
      {account ? (
        <div className={styles.form}>
          {message && (
            <blockquote className={styles.quote}>
              <bdi>{messageText(message.body)}</bdi>
            </blockquote>
          )}
          <fieldset
            ref={reasons}
            role="radiogroup"
            aria-labelledby={`${group}-question`}
            aria-describedby={isMissing ? `${group}-missing` : undefined}
            aria-invalid={isMissing || undefined}
            aria-required
            className={styles.reasons}
          >
            <legend id={`${group}-question`}>
              {t(message ? Channel.reportMessageQuestion : Channel.reportQuestion)}
            </legend>
            {isMissing && (
              <p id={`${group}-missing`} role="alert" className={styles.missing}>
                {t(Localization.Platform.Account.required)}
              </p>
            )}
            {REASONS.map(value => (
              <label key={value}>
                <input
                  type="radio"
                  name={group}
                  value={value}
                  checked={reason === value}
                  onChange={() => {
                    setReason(value);
                    setIsMissing(false);
                  }}
                />
                <span>{t(Channel.Reasons[value])}</span>
              </label>
            ))}
          </fieldset>
          <Field label={t(Channel.reportDetails)} error={error ? t(errorKey(error)) : undefined}>
            {control => (
              <textarea
                {...control}
                className={styles.details}
                rows={3}
                maxLength={MOST_DETAILS}
                value={details}
                onChange={event => setDetails(event.target.value)}
              />
            )}
          </Field>
          {message && <p className={styles.hint}>{t(Channel.reportMessageHint)}</p>}
        </div>
      ) : (
        <p className={styles.guest}>{t(Errors.signed_out)}</p>
      )}
    </Modal>
  );
};
