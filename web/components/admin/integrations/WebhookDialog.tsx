import { FC, useEffect, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { Refresh01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { DEFAULT_TEXTFIELD_URL_PATTERN, isValidUrl } from '../../../utils/validators';
import { Icon } from '../../ui/Icon/Icon';
import { CheckRows } from '../data/CheckRows';
import { DialogField } from '../data/DialogField';
import { webhookEvents } from './webhookEvents';
import styles from './integrations.module.scss';

export type WebhookDialogProps = {
  open: boolean;
  // Offers the events that only happen on a federated server.
  federated: boolean;
  makeSecret: () => string;
  onClose: () => void;
  // A rejection is shown in the dialog.
  onCreate: (url: string, events: string[], secret: string) => Promise<void>;
};

const { Webhooks: W, Data } = Localization.Admin;

// Asks where to send what, and signs it with a secret.
export const WebhookDialog: FC<WebhookDialogProps> = ({
  open,
  federated,
  makeSecret,
  onClose,
  onCreate,
}) => {
  const { t } = useTranslation();
  const [url, setUrl] = useState('');
  const [secret, setSecret] = useState('');
  const [events, setEvents] = useState<string[]>([]);
  const [checkUrl, setCheckUrl] = useState(false);
  const [tried, setTried] = useState(false);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState('');

  useEffect(() => {
    if (!open) return;
    setUrl('');
    setSecret(makeSecret());
    setEvents([]);
    setCheckUrl(false);
    setTried(false);
    setFailure('');
  }, [open]);

  const validUrl = isValidUrl(url);
  const urlError = (tried || (checkUrl && url)) && !validUrl ? t(W.urlInvalid) : undefined;
  const secretError = tried && !secret ? t(W.secretMissing) : undefined;
  const eventsError = tried && events.length === 0 ? t(W.eventsMissing) : undefined;

  const create = async () => {
    if (busy) return;
    setTried(true);
    if (!validUrl || !secret || events.length === 0) {
      if (!validUrl) document.getElementById('webhook-url')?.focus();
      return;
    }
    setBusy(true);
    setFailure('');
    try {
      await onCreate(url, events, secret);
      onClose();
    } catch (error) {
      setFailure(error?.message || t(W.createFailed));
    }
    setBusy(false);
  };

  const groups = webhookEvents.map(group => ({
    ...group,
    events: group.events.filter(
      event => federated || event.value !== 'FEDIVERSE_ENGAGEMENT_FOLLOW',
    ),
  }));

  return (
    <Modal
      destroyOnHidden
      width={600}
      centered
      classNames={{ body: styles.scroll }}
      open={open}
      onCancel={onClose}
      title={t(W.newWebhook)}
      footer={
        <>
          <Button onClick={onClose}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={busy} onClick={create}>
            {t(W.create)}
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={event => {
          event.preventDefault();
          create();
        }}
      >
        <DialogField id="webhook-url" label={t(W.url)} hint={t(W.urlHint)} error={urlError}>
          <Input
            autoFocus
            id="webhook-url"
            type="url"
            inputMode="url"
            pattern={DEFAULT_TEXTFIELD_URL_PATTERN}
            value={url}
            status={urlError ? 'error' : undefined}
            aria-describedby="webhook-url-error"
            placeholder="https://example.com/hooks/stream"
            onBlur={() => setCheckUrl(true)}
            onChange={event => setUrl(event.target.value.trim())}
          />
        </DialogField>
        <DialogField
          id="webhook-secret"
          label={t(W.secret)}
          hint={t(W.secretHint)}
          error={secretError}
        >
          <span className={styles.secret}>
            <Input.Password
              id="webhook-secret"
              name="webhook-secret"
              autoComplete="off"
              value={secret}
              status={secretError ? 'error' : undefined}
              aria-describedby="webhook-secret-error"
              onChange={event => setSecret(event.target.value.trim())}
            />
            <Button
              aria-label={t(W.newSecret)}
              title={t(W.newSecret)}
              icon={<Icon icon={Refresh01Icon} size={16} />}
              onClick={() => setSecret(makeSecret())}
            />
          </span>
        </DialogField>
        <div className={styles.eventsLabel}>{t(W.events)}</div>
        {groups.map(group => {
          const own = group.events.map(event => event.value);
          return (
            <CheckRows
              dense
              key={group.key}
              legend={t(group.name)}
              value={events.filter(event => own.includes(event))}
              onChange={next =>
                setEvents(current => [...current.filter(event => !own.includes(event)), ...next])
              }
              rows={group.events.map(event => ({
                value: event.value,
                label: t(event.name),
                description: t(event.description),
              }))}
            />
          );
        })}
        {(eventsError || failure) && (
          <p className={styles.failure} role="alert">
            {eventsError || failure}
          </p>
        )}
      </form>
    </Modal>
  );
};
