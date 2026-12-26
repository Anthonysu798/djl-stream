import { FC, ReactNode, useState } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Modal } from '../../ui/Modal/Modal';
import { Button } from '../Button/Button';
import styles from './ConfirmDialog.module.scss';

export type ConfirmDialogProps = {
  title: string;
  // What happens then, and whether it can be undone.
  children: ReactNode;
  // Repeats the action. Never "OK".
  confirmLabel: string;
  cancelLabel?: string;
  open: boolean;
  onClose: () => void;
  // The dialog waits for it, and closes unless the answer is false.
  onConfirm: () => Promise<boolean | void>;
};

export const ConfirmDialog: FC<ConfirmDialogProps> = ({
  title,
  children,
  confirmLabel,
  cancelLabel,
  open,
  onClose,
  onConfirm,
}) => {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);

  const confirm = async () => {
    setBusy(true);
    const done = await onConfirm();
    setBusy(false);
    if (done !== false) onClose();
  };

  return (
    <Modal
      open={open}
      title={title}
      width="440px"
      handleCancel={onClose}
      footer={
        <>
          <Button onClick={onClose} data-autofocus>
            {cancelLabel ?? t(Localization.Common.cancel)}
          </Button>
          <Button variant="danger" busy={busy} onClick={confirm}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <p className={styles.text}>{children}</p>
    </Modal>
  );
};
