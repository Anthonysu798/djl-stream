import { Button, Input } from 'antd';
import React, { FC, useEffect, useState } from 'react';
import { useTranslation } from 'next-export-i18n';
import { isValidFediverseAccount } from '../../../utils/validators';
import {
  getPendingFediverseAuth,
  setPendingFediverseAuth,
  clearPendingFediverseAuth,
} from '../../../utils/fediverseAuthSession';
import { AuthPanel } from '../AuthModal/AuthPanel';
import panelStyles from '../AuthModal/AuthPanel.module.scss';
import { CodeInput } from './CodeInput';
import styles from './FediAuthModal.module.scss';
import { Localization } from '../../../types/localization';

const copy = Localization.Frontend.FediAuthModal;
const CODE_LENGTH = 6;

export type FediAuthModalProps = {
  authenticated: boolean;
  displayName: string;
  accessToken: string;
};

export const FediAuthModal: FC<FediAuthModalProps> = ({
  authenticated,
  displayName,
  accessToken,
}) => {
  const { t } = useTranslation();
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [valid, setValid] = useState(false);
  const [account, setAccount] = useState('');
  const [code, setCode] = useState('');
  const [verifyingCode, setVerifyingCode] = useState(false);

  // Restore an in-progress verification if the viewer left and came back (e.g.
  // backgrounded the tab to copy their code) within the OTP lifetime.
  useEffect(() => {
    const pending = getPendingFediverseAuth();
    if (pending) {
      setAccount(pending.account);
      setValid(isValidFediverseAccount(pending.account));
      setVerifyingCode(true);
    }
  }, []);

  const errorMessageText = errorMessage?.includes('url does not support indieauth')
    ? t(Localization.Frontend.IndieAuthModal.unsupportedUrl)
    : errorMessage;

  const validate = (acct: string) => {
    setValid(isValidFediverseAccount(acct));
  };

  const onAccountChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setAccount(e.target.value);
    validate(e.target.value);
  };

  const makeRequest = async (url, data) => {
    const rawResponse = await fetch(url, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(data),
    });

    let content: { message?: string } = {};
    try {
      content = await rawResponse.json();
    } catch {
      // Non-JSON response; the status check below handles it.
    }

    if (content.message) {
      // Callers set the error message, so just surface it.
      setLoading(false);
      throw new Error(content.message);
    }
    if (!rawResponse.ok) {
      setLoading(false);
      throw new Error(t(Localization.Frontend.AuthModal.genericError));
    }
  };

  const submitCodePressed = async () => {
    if (code.length < CODE_LENGTH || loading) {
      return;
    }

    setLoading(true);
    setErrorMessage(null);
    const url = `/api/auth/fediverse/verify?accessToken=${accessToken}`;
    const data = { code };

    try {
      await makeRequest(url, data);

      // Verified. Drop the persisted state and reload the page.
      clearPendingFediverseAuth();
      window.location.href = '/';
    } catch (e) {
      console.error(e);
      setErrorMessage(e.message);
    }
    setLoading(false);
  };

  const submitAccountPressed = async () => {
    if (!valid || loading) {
      return;
    }

    setLoading(true);
    setErrorMessage(null);
    const url = `/api/auth/fediverse?accessToken=${accessToken}`;
    const normalizedAccount = account.replace(/^@+/, '');
    const data = { account: normalizedAccount };

    try {
      await makeRequest(url, data);
      setPendingFediverseAuth(normalizedAccount);
      setVerifyingCode(true);
    } catch (e) {
      console.error(e);
      setErrorMessage(e.message);
    }
    setLoading(false);
  };

  const resetAccount = () => {
    clearPendingFediverseAuth();
    setVerifyingCode(false);
    setCode('');
    setErrorMessage(null);
  };

  const inputCodeStep = (
    <form
      onSubmit={event => {
        event.preventDefault();
        submitCodePressed();
      }}
    >
      <label htmlFor="fediauth-code" className={styles.codeLabel}>
        {t(copy.codeDescription)} <strong>{account.replace(/^@+/, '')}</strong>
      </label>
      <CodeInput
        id="fediauth-code"
        value={code}
        length={CODE_LENGTH}
        invalid={!!errorMessage}
        autoFocus
        onChange={value => {
          setCode(value);
          setErrorMessage(null);
        }}
      />
      <p className={styles.help}>{t(copy.codeHelp)}</p>
      <div className={styles.actions}>
        <Button
          type="primary"
          size="large"
          htmlType="submit"
          loading={loading}
          disabled={code.length < CODE_LENGTH}
        >
          {t(copy.verifyButton)}
        </Button>
        <Button type="text" size="large" onClick={resetAccount}>
          {t(copy.changeAccount)}
        </Button>
      </div>
    </form>
  );

  const inputAccountStep = (
    <label htmlFor="fediauth-account">
      <span className={panelStyles.label}>{t(copy.accountLabel)}</span>
      <Input.Search
        id="fediauth-account"
        size="large"
        prefix="@"
        onChange={onAccountChange}
        value={account}
        placeholder="youraccount@yourserver.com"
        inputMode="email"
        autoCapitalize="none"
        autoCorrect="off"
        status={!valid && account.length > 0 ? 'error' : undefined}
        onSearch={submitAccountPressed}
        enterButton={
          <Button type="primary" disabled={!valid} loading={loading}>
            {t(copy.sendCode)}
          </Button>
        }
      />
    </label>
  );

  return (
    <AuthPanel
      authenticated={authenticated}
      displayName={displayName}
      description={t(copy.description)}
      errorMessage={errorMessageText}
      learnTitle={t(copy.learnTitle)}
      learnContent={<p>{t(copy.learnDescription)}</p>}
    >
      {verifyingCode ? inputCodeStep : inputAccountStep}
    </AuthPanel>
  );
};
