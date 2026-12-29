import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';
import styles from './platform.module.scss';

const { Operator } = Localization.Platform;
const { Data, Users } = Localization.Admin;

export type DeleteAccountDialogProps = {
  // The username of the account.
  name: string;
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onDelete: () => Promise<boolean>;
};

// For requests to delete somebody's data. Nothing brings it back, so the name
// has to be typed.
export const DeleteAccountDialog: FC<DeleteAccountDialogProps> = ({ name, onClose, onDelete }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);
  const isSure = typed.trim().toLowerCase() === name.toLowerCase();

  const remove = async () => {
    if (busy || !isSure) return;
    setBusy(true);
    const worked = await onDelete();
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={520}
      title={t(Users.deleteTitle, { name })}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" danger disabled={!isSure} loading={busy} onClick={remove}>
            {t(Operator.deleteForGood)}
          </Button>
        </>
      }
    >
      <p className={styles.lead}>{t(Operator.deleteAccountBody)}</p>
      <p className={styles.lead}>{t(Operator.deleteAccountHint)}</p>
      <form
        onSubmit={event => {
          event.preventDefault();
          remove();
        }}
      >
        <DialogField id="delete-name" label={t(Operator.typeName, { name })}>
          <Input
            autoFocus
            id="delete-name"
            value={typed}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            onChange={event => setTyped(event.target.value)}
          />
        </DialogField>
      </form>
    </Modal>
  );
};
