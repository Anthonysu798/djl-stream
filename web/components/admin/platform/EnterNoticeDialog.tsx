import { FC, useEffect, useRef, useState } from 'react';
import { Button, Checkbox, Input, Modal } from 'antd';
import { format, subMonths } from 'date-fns';
import { platformApi, PlatformApiError } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useReturnFocus } from '../../../utils/useReturnFocus';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { errorKey } from '../../platform/errors';
import { DialogField } from '../data/DialogField';
import { noticeSignedOut, useProblemText } from './usePlatformRequest';
import platform from './platform.module.scss';

const { Account, Copyright: Form, Operator, Safety } = Localization.Platform;
const { Copyright } = Safety;
const { Data } = Localization.Admin;

// The limits of the server, see services/copyright/form.go.
const MAX = { name: 200, email: 254, channel: 300, text: 20_000 };

type Name = keyof typeof MAX;

// The fields from top to bottom, by what the server calls them.
const FIELDS = ['name', 'email', 'channel', 'receivedAt', 'text'];
const idOf = (field: string) => (field === 'receivedAt' ? 'enter-day' : `enter-${field}`);

const dayOf = (date: Date) => format(date, 'yyyy-MM-dd');

export type EnterNoticeDialogProps = {
  onClose: () => void;
  onEntered: (id: string) => void;
};

// Takes a notice that came by email or post.
export const EnterNoticeDialog: FC<EnterNoticeDialogProps> = ({ onClose, onEntered }) => {
  useReturnFocus();
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const textOf = useProblemText();
  const [typed, setTyped] = useState({ name: '', email: '', channel: '', text: '' });
  const [day, setDay] = useState(dayOf(new Date()));
  const [channelGone, setChannelGone] = useState(false);
  // The name of a channel that the server does not know.
  const [unknown, setUnknown] = useState('');
  const [problems, setProblems] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  // The focus goes to the first field that has to change.
  const isNew = useRef(false);
  useEffect(() => {
    if (!isNew.current) return;
    isNew.current = false;
    const first = FIELDS.find(field => problems[field]);
    if (first) document.getElementById(idOf(first))?.focus();
  }, [problems]);
  const showProblems = (found: Record<string, string>) => {
    isNew.current = true;
    setProblems(found);
  };

  const enter = async () => {
    if (busy) return;
    const missing = (['name', 'channel', 'text'] as Name[]).filter(name => !typed[name].trim());
    if (!day) missing.push('receivedAt' as Name);
    if (missing.length > 0) {
      showProblems(Object.fromEntries(missing.map(name => [name, t(Account.required)])));
      return;
    }
    setBusy(true);
    try {
      const { notice } = await platformApi.enterCopyrightNotice({
        ...typed,
        channelGone: channelGone && typed.channel === unknown,
        // The middle of the day is that day for nearly everybody.
        receivedAt: new Date(`${day}T12:00:00`).toISOString(),
      });
      toast({ type: 'success', title: t(Copyright.enterDone) });
      onEntered(notice.id);
    } catch (error) {
      if (!noticeSignedOut(error)) {
        const { code, field } = error as PlatformApiError;
        if (code === 'channel_unknown') setUnknown(typed.channel);
        showProblems({
          [field ?? 'form']: code === 'invalid' ? textOf(error) : t(errorKey(error)),
        });
      }
      setBusy(false);
    }
  };

  const change = (name: Name, value: string) => {
    setTyped({ ...typed, [name]: value });
    setProblems({ ...problems, [name]: '', form: '' });
  };

  const control = (name: Name) => ({
    id: idOf(name),
    value: typed[name],
    maxLength: MAX[name],
    autoComplete: 'off',
    status: problems[name] ? ('error' as const) : undefined,
    'aria-invalid': problems[name] ? true : undefined,
    'aria-describedby': `enter-${name}-error`,
    onChange: (event: { target: { value: string } }) => change(name, event.target.value),
  });

  return (
    <Modal
      open
      centered
      width={600}
      title={t(Copyright.enter)}
      onCancel={onClose}
      footer={
        <>
          {problems.form && (
            <p role="alert" className={platform.failure}>
              {problems.form}
            </p>
          )}
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={enter}>
            {t(Data.save)}
          </Button>
        </>
      }
    >
      <p className={platform.lead}>{t(Copyright.enterBody)}</p>
      <DialogField id="enter-name" label={t(Copyright.senderName)} error={problems.name}>
        <Input autoFocus {...control('name')} />
      </DialogField>
      <DialogField
        id="enter-email"
        label={t(Copyright.senderEmail)}
        optional={t(Data.optional)}
        error={problems.email}
      >
        <Input type="email" {...control('email')} />
      </DialogField>
      <DialogField
        id="enter-channel"
        label={t(Operator.channel)}
        hint={t(Copyright.channelHint)}
        error={problems.channel}
      >
        <Input autoCapitalize="none" spellCheck={false} {...control('channel')} />
        {unknown && typed.channel === unknown && (
          <Checkbox checked={channelGone} onChange={event => setChannelGone(event.target.checked)}>
            {t(Form.channelGone)}
          </Checkbox>
        )}
      </DialogField>
      <DialogField id="enter-day" label={t(Copyright.receivedOn)} error={problems.receivedAt}>
        <Input
          id="enter-day"
          type="date"
          className={platform.day}
          value={day}
          min={dayOf(subMonths(new Date(), 6))}
          max={dayOf(new Date())}
          aria-describedby="enter-day-error"
          onChange={event => {
            setDay(event.target.value);
            setProblems({ ...problems, receivedAt: '' });
          }}
        />
      </DialogField>
      <DialogField
        id="enter-text"
        label={t(Copyright.wholeNotice)}
        hint={t(Copyright.wholeNoticeHint)}
        error={problems.text}
      >
        <Input.TextArea {...control('text')} rows={8} />
      </DialogField>
    </Modal>
  );
};
