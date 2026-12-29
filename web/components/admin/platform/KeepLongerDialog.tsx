import { FC, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { addDays, addYears, format } from 'date-fns';
import { AccountRecord } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { DialogField } from '../data/DialogField';

const { Safety } = Localization.Platform;
const { Data } = Localization.Admin;

// How a date field has its value.
const dayOf = (date: Date) => format(date, 'yyyy-MM-dd');

export type KeepLongerDialogProps = {
  record: AccountRecord;
  onClose: () => void;
  // Answers whether it worked. The dialog stays open if not.
  onKeep: (until: Date) => Promise<boolean>;
};

// Moves the day on which a record is deleted.
export const KeepLongerDialog: FC<KeepLongerDialogProps> = ({ record, onClose, onKeep }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const earliest = dayOf(addDays(new Date(record.keepUntil), 1));
  const latest = dayOf(addYears(new Date(), 2));
  // A year, which is what Canadian law is about to ask for after a report.
  const suggested = dayOf(addYears(new Date(record.createdAt), 1));
  const [day, setDay] = useState(
    suggested > earliest && suggested <= latest ? suggested : earliest,
  );
  const [busy, setBusy] = useState(false);
  // It is kept for as long as it can be, until some of that time has passed.
  const isAtEnd = earliest > latest;
  const isRight = day >= earliest && day <= latest;

  const keep = async () => {
    if (busy || !isRight) return;
    setBusy(true);
    // The whole day counts, where the operator is.
    const worked = await onKeep(new Date(`${day}T23:59:59`));
    setBusy(false);
    if (worked) onClose();
  };

  return (
    <Modal
      open
      centered
      width={480}
      title={t(Safety.keepLongerTitle, { name: record.username })}
      onCancel={onClose}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" disabled={!isRight} loading={busy} onClick={keep}>
            {t(Data.save)}
          </Button>
        </>
      }
    >
      <form
        onSubmit={event => {
          event.preventDefault();
          keep();
        }}
      >
        <DialogField
          id="keep-until"
          label={t(Safety.keptUntil)}
          hint={t(isAtEnd ? Safety.keepLongerEnd : Safety.keepLongerHint)}
        >
          <Input
            autoFocus
            id="keep-until"
            type="date"
            value={isAtEnd ? dayOf(new Date(record.keepUntil)) : day}
            disabled={isAtEnd}
            min={earliest}
            max={latest}
            aria-describedby="keep-until-error"
            onChange={event => setDay(event.target.value)}
          />
        </DialogField>
      </form>
    </Modal>
  );
};
