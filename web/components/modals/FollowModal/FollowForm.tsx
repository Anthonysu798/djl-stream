import { FC, useId, useState } from 'react';
import { Input, Button, Alert } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import styles from './FollowModal.module.scss';
import { isValidFediverseAccount, isValidUrl } from '../../../utils/validators';
import { Translation } from '../../ui/Translation/Translation';
import { Localization } from '../../../types/localization';

const ENDPOINT = '/api/remotefollow';
const JOIN_URL = 'https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#fediverse';
const copy = Localization.Frontend.FollowModal;

export type FollowFormProps = {
  handleClose?: () => void;
};

export const FollowForm: FC<FollowFormProps> = ({ handleClose }: FollowFormProps) => {
  const [remoteAccount, setRemoteAccount] = useState('');
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const { t } = useTranslation();
  const fieldId = useId();
  const valid = isValidFediverseAccount(remoteAccount);

  const remoteFollowButtonPressed = async () => {
    if (!valid || loading) {
      return;
    }

    setLoading(true);
    setErrorMessage(null);

    try {
      const sanitizedAccount = remoteAccount.replace(/^@+/, '');
      const request = { account: sanitizedAccount };
      const rawResponse = await fetch(ENDPOINT, {
        method: 'POST',
        body: JSON.stringify(request),
      });
      const result = await rawResponse.json();

      // The other server chose this address, which can be anything, and its page
      // has no business with this one.
      if (result.redirectUrl && !isValidUrl(result.redirectUrl)) {
        setErrorMessage(t(copy.unableToFollow) || 'Unable to follow.');
        setLoading(false);
        return;
      }
      if (result.redirectUrl) {
        window.open(result.redirectUrl, '_blank', 'noopener');
        handleClose?.();
      }
      if (!result.success) {
        setErrorMessage(result.message);
      } else if (!result.redirectUrl) {
        setErrorMessage(t(copy.unableToFollow) || 'Unable to follow.');
      }
    } catch (e) {
      setErrorMessage(e.message);
    }
    setLoading(false);
  };

  return (
    <form
      className={styles.form}
      onSubmit={event => {
        event.preventDefault();
        remoteFollowButtonPressed();
      }}
    >
      {errorMessage && (
        <Alert
          title={<Translation translationKey={copy.followError} defaultText="Could not follow" />}
          description={errorMessage}
          type="error"
          showIcon
          closable={{ onClose: () => setErrorMessage(null) }}
          className={styles.errorAlert}
        />
      )}

      <label htmlFor={fieldId} className={styles.label}>
        <Translation translationKey={copy.instructions} defaultText="Your Fediverse account" />
      </label>
      <Input
        id={fieldId}
        value={remoteAccount}
        size="large"
        onChange={e => setRemoteAccount(e.target.value)}
        placeholder={t(copy.accountPlaceholder)}
        inputMode="email"
        autoCapitalize="none"
        autoCorrect="off"
        autoComplete="off"
      />
      <p className={styles.hint}>
        <Translation
          translationKey={copy.redirectMessage}
          defaultText="Your own server opens in a new tab and asks you to confirm."
        />
      </p>
      <div className={styles.buttons}>
        <Button type="primary" size="large" htmlType="submit" disabled={!valid} loading={loading}>
          <Translation translationKey={copy.followButton} defaultText="Follow" />
        </Button>
        <Button type="text" size="large" onClick={() => window.open(JOIN_URL, '_blank')}>
          <Translation translationKey={copy.joinFediverse} defaultText="Join the Fediverse" />
        </Button>
      </div>
    </form>
  );
};
