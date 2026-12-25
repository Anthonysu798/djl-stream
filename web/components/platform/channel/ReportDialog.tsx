import { FC, useId, useState } from 'react';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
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
  handle: string;
  name: string;
  open: boolean;
  onClose: () => void;
};

// Tells the operator what is wrong with a channel.
export const ReportDialog: FC<ReportDialogProps> = ({ handle, name, open, onClose }) => {
  const { t } = useTranslation();
  const { account } = useSession();
  const { toast } = useToastStack();
  const group = useId();
  const [reason, setReason] = useState<Reason>();
  const [details, setDetails] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<unknown>();

  const close = () => {
    setReason(undefined);
    setDetails('');
    setError(undefined);
    onClose();
  };

  const send = async () => {
    setBusy(true);
    setError(undefined);
    try {
      await platformApi.reportChannel(handle, { reason, details: details.trim() || undefined });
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
      title={t(Channel.reportTitle, { name })}
      width="440px"
      handleCancel={close}
      footer={
        <>
          <Button onClick={close}>{t(Localization.Common.cancel)}</Button>
          {account ? (
            <Button variant="primary" busy={busy} disabled={!reason} onClick={send}>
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
          <fieldset className={styles.reasons}>
            <legend>{t(Channel.reportQuestion)}</legend>
            {REASONS.map(value => (
              <label key={value}>
                <input
                  type="radio"
                  name={group}
                  value={value}
                  checked={reason === value}
                  onChange={() => setReason(value)}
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
        </div>
      ) : (
        <p className={styles.guest}>{t(Errors.signed_out)}</p>
      )}
    </Modal>
  );
};
