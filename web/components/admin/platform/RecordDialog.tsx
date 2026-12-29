import { FC, useState } from 'react';
import { Button, Input, Modal, Select } from 'antd';
import { AccountRecordKind } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';
import styles from './platform.module.scss';

const { Safety } = Localization.Platform;
const { Data } = Localization.Admin;

// The limit of the server, see services/accounts/records.go.
const MAX_NOTE = 1000;

export type RecordDialogProps = {
  // The username of the account.
  name: string;
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onKeep: (kind: AccountRecordKind, note: string) => Promise<boolean>;
};

// Keeps what is known about an account, before it can change or disappear.
export const RecordDialog: FC<RecordDialogProps> = ({ name, onClose, onKeep }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [kind, setKind] = useState<AccountRecordKind>('safety');
  const [note, setNote] = useState('');
  const [busy, setBusy] = useState(false);

  const keep = async () => {
    if (busy) return;
    setBusy(true);
    const worked = await onKeep(kind, note.trim());
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={520}
      title={t(Safety.recordTitle, { name })}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={keep}>
            {t(Safety.keepRecord)}
          </Button>
        </>
      }
    >
      <p className={styles.lead}>{t(Safety.recordBody)}</p>
      <DialogField
        id="record-kind"
        label={t(Safety.recordKind)}
        hint={t(kind === 'copyright' ? Safety.keptMonths : Safety.keptDays)}
      >
        <Select
          autoFocus
          id="record-kind"
          className={styles.wide}
          value={kind}
          aria-describedby="record-kind-error"
          onChange={setKind}
          options={(['safety', 'copyright', 'other'] as const).map(value => ({
            value,
            label: t(Safety.Kinds[value]),
          }))}
        />
      </DialogField>
      <DialogField id="record-note" label={t(Safety.note)} optional={t(Data.optional)}>
        <Input.TextArea
          id="record-note"
          value={note}
          maxLength={MAX_NOTE}
          rows={3}
          onChange={event => setNote(event.target.value)}
        />
      </DialogField>
    </Modal>
  );
};
