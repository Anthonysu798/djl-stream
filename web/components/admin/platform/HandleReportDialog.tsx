import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';

const { Operator, Safety } = Localization.Platform;
const { Data } = Localization.Admin;

// The limit of the server, see services/channels/reports.go.
const MAX_NOTE = 500;

export type HandleReportDialogProps = {
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onHandle: (note: string) => Promise<boolean>;
};

// Asks what was done, which can also be nothing.
export const HandleReportDialog: FC<HandleReportDialogProps> = ({ onClose, onHandle }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [note, setNote] = useState('');
  const [busy, setBusy] = useState(false);

  const handle = async () => {
    if (busy) return;
    setBusy(true);
    const worked = await onHandle(note.trim());
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={480}
      title={t(Safety.handleTitle)}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={handle}>
            {t(Operator.markHandled)}
          </Button>
        </>
      }
    >
      <DialogField
        id="handle-note"
        label={t(Safety.handleNote)}
        optional={t(Data.optional)}
        hint={t(Safety.handleHint)}
      >
        <Input.TextArea
          autoFocus
          id="handle-note"
          value={note}
          maxLength={MAX_NOTE}
          rows={3}
          aria-describedby="handle-note-error"
          onChange={event => setNote(event.target.value)}
        />
      </DialogField>
    </Modal>
  );
};
