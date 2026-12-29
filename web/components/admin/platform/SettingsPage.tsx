import { ChangeEvent, FC, ReactNode, useCallback, useEffect, useId, useState } from 'react';
import { Button, Input, InputNumber, Select, Switch } from 'antd';
import { PlatformOperator, PlatformSettings } from '../../../interfaces/platform';
import { PlatformApiError, platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { useTranslation } from '../../../utils/useTranslation';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { Loader } from '../../ui/Loader/Loader';
import { LoadFailed } from '../data/LoadFailed';
import { PageHeader, Panel } from '../ui/AdminPage';
import { Field, FieldFooter } from '../ui/Field';
import { noticeSignedOut, usePlatformRequest, useProblemText } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Creator, Operator } = Localization.Platform;
const { Form, Shell, SignIn } = Localization.Admin;

// The limit of the server for texts, see webserver/handlers/platform/adminAccounts.go.
const MAX_LENGTH = 300;

// Where mail servers listen, by encryption.
const USUAL_PORTS: Partial<Record<PlatformSettings['smtpSecurity'], number>> = {
  starttls: 587,
  tls: 465,
};

type Edits = Partial<PlatformSettings>;

type SectionProps = {
  saved: PlatformSettings;
  onSaved: (settings: PlatformSettings) => void;
};

// The unsaved edits of one panel. Saving sends them with everything else the way
// it was saved last, because the server takes the settings as a whole.
const useEdits = ({ saved, onSaved }: SectionProps) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const textOf = useProblemText();
  const [edits, setEdits] = useState<Edits>({});
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<{ text: string; field?: string } | null>(null);

  // By content, because who runs the site is an object.
  const isDirty = Object.entries(edits).some(
    ([name, value]) =>
      JSON.stringify(value) !== JSON.stringify(saved[name as keyof PlatformSettings]),
  );
  useUnsavedChanges(isDirty);

  const discard = () => {
    setEdits({});
    setError(null);
  };

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      onSaved(await platformApi.updatePlatformSettings({ ...saved, ...edits }));
      setEdits({});
      toast({ type: 'success', title: t(Shell.saved) });
    } catch (problem) {
      if (!noticeSignedOut(problem)) {
        setError({
          text: textOf(problem),
          field: problem instanceof PlatformApiError ? problem.field : undefined,
        });
      }
    }
    setBusy(false);
  };

  const footer: ReactNode = (
    <FieldFooter open={isDirty}>
      {error && (
        <p className={styles.failure} role="alert">
          {error.text}
        </p>
      )}
      <Button type="text" onClick={discard}>
        {t(Form.reset)}
      </Button>
      <Button type="primary" loading={busy} onClick={save}>
        {t(Form.save)}
      </Button>
    </FieldFooter>
  );

  return {
    values: { ...saved, ...edits },
    change: (part: Edits) => {
      setEdits(before => ({ ...before, ...part }));
      setError(null);
    },
    statusOf: (field: keyof PlatformSettings | `operator.${keyof PlatformOperator}`) =>
      error?.field === field ? ('error' as const) : undefined,
    isDirty,
    footer,
  };
};

const GeneralSection: FC<SectionProps> = props => {
  const { t } = useTranslation();
  const id = useId();
  const { values, change, statusOf, footer } = useEdits(props);
  return (
    <Panel>
      <Field
        compact
        label={t(Operator.signups)}
        tip={t(Operator.signupsHint)}
        labelId={`${id}-signups`}
      >
        <Switch
          checked={values.signupsOpen}
          aria-labelledby={`${id}-signups`}
          onChange={signupsOpen => change({ signupsOpen })}
        />
      </Field>
      <Field label={t(Operator.liveLimit)} tip={t(Operator.liveLimitHint)} htmlFor={`${id}-limit`}>
        <InputNumber
          id={`${id}-limit`}
          min={0}
          max={1000}
          precision={0}
          value={values.maxLiveChannels}
          status={statusOf('maxLiveChannels')}
          onChange={maxLiveChannels => change({ maxLiveChannels: maxLiveChannels ?? 0 })}
        />
      </Field>
      <Field
        label={t(Operator.streamServer)}
        tip={t(Operator.streamServerHint)}
        htmlFor={`${id}-server`}
      >
        <Input
          id={`${id}-server`}
          type="url"
          value={values.streamServerUrl}
          placeholder="rtmp://stream.example.com:1935/live"
          autoComplete="off"
          spellCheck={false}
          status={statusOf('streamServerUrl')}
          onChange={event => change({ streamServerUrl: event.target.value.trim() })}
        />
      </Field>
      {footer}
    </Panel>
  );
};

const OperatorSection: FC<SectionProps> = props => {
  const { t } = useTranslation();
  const id = useId();
  const { values, change, statusOf, footer } = useEdits(props);
  const { operator } = values;

  const input = (name: keyof PlatformOperator) => ({
    id: `${id}-${name}`,
    value: operator[name],
    maxLength: MAX_LENGTH,
    autoComplete: 'off',
    status: statusOf(`operator.${name}`),
    onChange: (event: ChangeEvent<HTMLInputElement>) =>
      change({ operator: { ...operator, [name]: event.target.value } }),
  });

  return (
    <Panel title={t(Operator.whoRuns)} description={t(Operator.whoRunsHint)}>
      <Field label={t(Operator.legalName)} htmlFor={`${id}-name`}>
        <Input {...input('name')} />
      </Field>
      <Field label={t(Operator.postalAddress)} htmlFor={`${id}-address`}>
        <Input {...input('address')} />
      </Field>
      <Field label={t(Operator.contact)} tip={t(Operator.contactHint)} htmlFor={`${id}-contact`}>
        <Input {...input('contact')} spellCheck={false} />
      </Field>
      <Field
        label={t(Operator.privacyPerson)}
        tip={t(Operator.privacyPersonHint)}
        htmlFor={`${id}-privacyPerson`}
      >
        <Input {...input('privacyPerson')} />
      </Field>
      <Field
        label={t(Operator.privacyContact)}
        tip={t(Operator.privacyContactHint)}
        htmlFor={`${id}-privacyContact`}
      >
        <Input {...input('privacyContact')} spellCheck={false} />
      </Field>
      <Field label={t(Operator.law)} tip={t(Operator.lawHint)} htmlFor={`${id}-law`}>
        <Input {...input('law')} />
      </Field>
      {footer}
    </Panel>
  );
};

const TestEmail: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const id = useId();
  const [to, setTo] = useState('');
  const [busy, setBusy] = useState(false);

  const send = async () => {
    if (!to || busy) return;
    setBusy(true);
    await run(() => platformApi.sendTestEmail({ to }), t(Operator.testSent));
    setBusy(false);
  };

  return (
    <Field label={t(Operator.testTo)} htmlFor={id}>
      <form
        className={styles.test}
        onSubmit={event => {
          event.preventDefault();
          send();
        }}
      >
        <Input
          id={id}
          type="email"
          value={to}
          autoComplete="email"
          onChange={event => setTo(event.target.value.trim())}
        />
        <Button htmlType="submit" loading={busy} disabled={!to}>
          {t(Operator.sendTest)}
        </Button>
      </form>
    </Field>
  );
};

const EmailSection: FC<SectionProps> = props => {
  const { t } = useTranslation();
  const id = useId();
  const { saved } = props;
  const { values, change, statusOf, isDirty, footer } = useEdits(props);
  return (
    <Panel title={t(Operator.email)} description={t(Operator.emailHint)}>
      <Field label={t(Operator.mailServer)} htmlFor={`${id}-host`}>
        <Input
          id={`${id}-host`}
          value={values.smtpHost}
          placeholder="smtp.example.com"
          autoComplete="off"
          spellCheck={false}
          status={statusOf('smtpHost')}
          onChange={event => change({ smtpHost: event.target.value.trim() })}
        />
      </Field>
      <Field label={t(Operator.port)} htmlFor={`${id}-port`}>
        <InputNumber
          id={`${id}-port`}
          className={styles.port}
          min={1}
          max={65535}
          precision={0}
          value={values.smtpPort}
          status={statusOf('smtpPort')}
          onChange={smtpPort => change({ smtpPort: smtpPort ?? saved.smtpPort })}
        />
      </Field>
      <Field label={t(Operator.encryption)} htmlFor={`${id}-security`}>
        <Select
          id={`${id}-security`}
          className={styles.wide}
          value={values.smtpSecurity}
          status={statusOf('smtpSecurity')}
          // The port goes along, unless somebody chose one of their own.
          onChange={smtpSecurity =>
            change({
              smtpSecurity,
              smtpPort:
                values.smtpPort === USUAL_PORTS[values.smtpSecurity]
                  ? (USUAL_PORTS[smtpSecurity] ?? values.smtpPort)
                  : values.smtpPort,
            })
          }
          options={[
            { value: 'starttls', label: 'STARTTLS (587)' },
            { value: 'tls', label: 'TLS (465)' },
            { value: 'none', label: t(Operator.noEncryption) },
          ]}
        />
      </Field>
      <Field label={t(Creator.username)} htmlFor={`${id}-user`}>
        <Input
          id={`${id}-user`}
          value={values.smtpUsername}
          autoComplete="off"
          spellCheck={false}
          status={statusOf('smtpUsername')}
          onChange={event => change({ smtpUsername: event.target.value.trim() })}
        />
      </Field>
      <Field label={t(SignIn.password)} htmlFor={`${id}-password`}>
        <Input.Password
          id={`${id}-password`}
          value={values.smtpPassword ?? ''}
          // The server never sends the password, only whether there is one. It
          // forgets it when the mail server changes.
          placeholder={
            saved.smtpPasswordSet && values.smtpHost === saved.smtpHost
              ? t(Operator.passwordSet)
              : undefined
          }
          autoComplete="new-password"
          status={statusOf('smtpPassword')}
          onChange={event => change({ smtpPassword: event.target.value || undefined })}
        />
      </Field>
      <Field label={t(Operator.sender)} htmlFor={`${id}-from`}>
        <Input
          id={`${id}-from`}
          value={values.smtpFrom}
          placeholder="hello@example.com"
          autoComplete="off"
          spellCheck={false}
          status={statusOf('smtpFrom')}
          onChange={event => change({ smtpFrom: event.target.value })}
        />
      </Field>
      {/* The test uses what is saved, not what is typed. */}
      {saved.smtpHost && !isDirty && <TestEmail />}
      {footer}
    </Panel>
  );
};

// What the operator decides about the platform.
export const SettingsPage: FC = () => {
  const { t } = useTranslation();
  // Null until the server has answered.
  const [settings, setSettings] = useState<PlatformSettings | null>(null);
  const [failed, setFailed] = useState(false);

  const load = useCallback(async () => {
    setFailed(false);
    try {
      setSettings(await platformApi.getPlatformSettings());
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const content = () => {
    if (failed) return <LoadFailed onRetry={load} />;
    if (!settings) {
      return (
        <div className={styles.loading}>
          <Loader />
        </div>
      );
    }
    return (
      <>
        <GeneralSection saved={settings} onSaved={setSettings} />
        <OperatorSection saved={settings} onSaved={setSettings} />
        <EmailSection saved={settings} onSaved={setSettings} />
      </>
    );
  };

  return (
    <>
      <PageHeader title={t(Operator.settings)} description={t(Operator.settingsHint)} />
      {content()}
    </>
  );
};
