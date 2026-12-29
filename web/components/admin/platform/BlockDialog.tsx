import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';

const { Safety } = Localization.Platform;
const { Data } = Localization.Admin;

// The limits of the server, see services/safety/blocks.go.
const MAX_SOURCE = 253;
const MAX_NOTE = 200;

export type BlockDialogProps = {
  onClose: () => void;
  // Answers what is wrong, or nothing when it worked.
  onBlock: (value: string, note: string) => Promise<string | undefined>;
};

export const BlockDialog: FC<BlockDialogProps> = ({ onClose, onBlock }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const [value, setValue] = useState('');
  const [note, setNote] = useState('');
  const [problem, setProblem] = useState<string>();
  const [busy, setBusy] = useState(false);

  const block = async () => {
    if (busy || !value.trim()) return;
    setBusy(true);
    const refusal = await onBlock(value.trim(), note.trim());
    setBusy(false);
    setProblem(refusal);
    if (!refusal) onClose();
  };

  return (
    <Modal
      open
      centered
      width={480}
      title={t(Safety.blockTitle)}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" disabled={!value.trim()} loading={busy} onClick={block}>
            {t(Safety.block)}
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={event => {
          event.preventDefault();
          block();
        }}
      >
        <DialogField
          id="block-source"
          label={t(Safety.source)}
          hint={t(Safety.sourceHint)}
          error={problem}
        >
          <Input
            autoFocus
            id="block-source"
            value={value}
            maxLength={MAX_SOURCE}
            autoComplete="off"
            autoCapitalize="none"
            spellCheck={false}
            status={problem ? 'error' : undefined}
            aria-describedby="block-source-error"
            onChange={event => {
              setValue(event.target.value);
              setProblem(undefined);
            }}
          />
        </DialogField>
        <DialogField id="block-note" label={t(Safety.note)} optional={t(Data.optional)}>
          <Input
            id="block-note"
            value={note}
            maxLength={MAX_NOTE}
            autoComplete="off"
            onChange={event => setNote(event.target.value)}
          />
        </DialogField>
        {/* Enter in either field blocks. */}
        <button type="submit" hidden aria-hidden="true" tabIndex={-1} />
      </form>
    </Modal>
  );
};
