import { FC, useEffect, useState } from 'react';
import { Button, Input, Modal } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { isValidUrl } from '../../../utils/validators';
import { Localization } from '../../../types/localization';
import { DialogField } from '../data/DialogField';
import styles from './FederatedServers.module.scss';

export interface FeatureStreamModalProps {
  open: boolean;
  onCancel: () => void;
  onOk: (url: string) => Promise<void>;
}

const { FeaturedStreams: F, Data } = Localization.Admin;

// People type "stream.example.com" and mean the https address.
const normalize = (value: string) => {
  const url = value.trim();
  return /^https?:\/\//.test(url) ? url : `https://${url}`;
};

// The reason an address cannot be featured, as a translation key.
const problemWith = (value: string): string | undefined => {
  if (!value.trim()) return F.enterStreamUrl;
  const url = normalize(value);
  if (!isValidUrl(url)) return F.enterValidUrl;
  const { protocol, port } = new URL(url);
  if (protocol !== 'https:') return F.onlyHttpsSupported;
  if (port && port !== '443') return F.onlyDefaultPortSupported;
  return undefined;
};

export const FeatureStreamModal: FC<FeatureStreamModalProps> = ({ open, onCancel, onOk }) => {
  const { t } = useTranslation();
  const [value, setValue] = useState('');
  const [checked, setChecked] = useState(false);
  const [loading, setLoading] = useState(false);
  const [failure, setFailure] = useState('');

  useEffect(() => {
    if (!open) return;
    setValue('');
    setChecked(false);
    setFailure('');
  }, [open]);

  const problem = problemWith(value);
  const error = checked && problem ? t(problem) : undefined;

  const submit = async () => {
    setChecked(true);
    if (problem) {
      document.getElementById('feature-url')?.focus();
      return;
    }
    setLoading(true);
    setFailure('');
    try {
      await onOk(normalize(value));
      onCancel();
    } catch (err) {
      setFailure(err?.message || t(F.failedToFeature));
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      destroyOnHidden
      width={520}
      open={open}
      onCancel={onCancel}
      title={t(F.modalTitle)}
      footer={
        <>
          <Button onClick={onCancel}>{t(Data.cancel)}</Button>
          <Button type="primary" loading={loading} onClick={submit}>
            {t(F.featureStreamAction)}
          </Button>
        </>
      }
    >
      <form
        noValidate
        onSubmit={event => {
          event.preventDefault();
          submit();
        }}
      >
        <DialogField
          id="feature-url"
          label={t(F.streamUrlLabel)}
          hint={t(F.streamUrlHelp)}
          error={error}
        >
          <Input
            autoFocus
            id="feature-url"
            type="url"
            inputMode="url"
            autoComplete="off"
            value={value}
            status={error ? 'error' : undefined}
            aria-describedby="feature-url-error"
            placeholder={t(F.streamUrlPlaceholder)}
            onBlur={() => value && setChecked(true)}
            onChange={event => setValue(event.target.value)}
          />
        </DialogField>
      </form>

      <div className={styles.needs}>
        <strong>{t(F.streamRequirements)}</strong>
        <ul>
          <li>{t(F.requirementSoftware)}</li>
          <li>{t(F.requirementHttps)}</li>
          <li>{t(F.requirementDefaultPort)}</li>
          <li>{t(F.requirementFeaturedStreams)}</li>
        </ul>
      </div>
      {failure && (
        <p className={styles.failure} role="alert">
          {failure}
        </p>
      )}
    </Modal>
  );
};
