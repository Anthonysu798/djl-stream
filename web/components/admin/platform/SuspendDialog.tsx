import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';
import styles from './platform.module.scss';

const { Operator } = Localization.Platform;
const { Data, Users } = Localization.Admin;

const MAX_REASON = 200;

export type SuspendDialogProps = {
  // The username of the account.
  name: string;
  // Filled in already, when it is about a report.
  initialReason?: string;
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onSuspend: (reason: string) => Promise<boolean>;
};

// Asks why, because somebody will want to know later.
export const SuspendDialog: FC<SuspendDialogProps> = ({
  name,
  initialReason = '',
  onClose,
  onSuspend,
}) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [reason, setReason] = useState(initialReason);
  const [isMissing, setIsMissing] = useState(false);
  const [busy, setBusy] = useState(false);

  const suspend = async () => {
    if (busy) return;
    if (!reason.trim()) {
      setIsMissing(true);
      return;
    }
    setBusy(true);
    const worked = await onSuspend(reason.trim());
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={480}
      title={t(Operator.suspendTitle, { name })}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" danger loading={busy} onClick={suspend}>
            {t(Operator.suspend)}
          </Button>
        </>
      }
    >
      <p className={styles.lead}>{t(Operator.suspendBody)}</p>
      <DialogField
        id="suspend-reason"
        label={t(Users.banReason)}
        hint={t(Operator.reasonHint)}
        error={isMissing && t(Operator.reasonMissing)}
      >
        <Input.TextArea
          autoFocus
          id="suspend-reason"
          value={reason}
          maxLength={MAX_REASON}
          rows={3}
          status={isMissing ? 'error' : undefined}
          aria-describedby="suspend-reason-error"
          onChange={event => {
            setReason(event.target.value);
            setIsMissing(false);
          }}
        />
      </DialogField>
    </Modal>
  );
};
