import { Input, Button } from 'antd';
import React, { FC, useState } from 'react';
import { useTranslation } from 'next-export-i18n';
import { isValidUrl } from '../../../utils/validators';
import { AuthPanel } from '../AuthModal/AuthPanel';
import panelStyles from '../AuthModal/AuthPanel.module.scss';
import { Localization } from '../../../types/localization';

const copy = Localization.Frontend.IndieAuthModal;

export type IndieAuthModalProps = {
  authenticated: boolean;
  displayName: string;
  accessToken: string;
};

export const IndieAuthModal: FC<IndieAuthModalProps> = ({
  authenticated,
  displayName,
  accessToken,
}) => {
  const { t } = useTranslation();
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [valid, setValid] = useState(false);
  const [host, setHost] = useState('');

  const errorMessageText = errorMessage?.includes('url does not support indieauth')
    ? t(copy.unsupportedUrl)
    : errorMessage;

  const onChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    // Don't allow people to type custom ports or protocols.
    const char = (e.nativeEvent as any).data;
    if (char === ':') {
      return;
    }

    // A pasted address brings its protocol along, which the field already shows.
    const value = e.target.value.replace(/^https?:\/\//i, '');
    setHost(value);
    setValid(isValidUrl(`https://${value}`) && value.includes('.'));
  };

  const submitButtonPressed = async () => {
    if (!valid || loading) {
      return;
    }

    setLoading(true);
    setErrorMessage(null);

    try {
      const url = `/api/auth/indieauth?accessToken=${accessToken}`;
      const h = `https://${host}`;
      const data = { authHost: h };
      const rawResponse = await fetch(url, {
        method: 'POST',
        headers: {
          Accept: 'application/json',
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(data),
      });

      const content = await rawResponse.json();
      if (content.message) {
        setErrorMessage(content.message);
        setLoading(false);
        return;
      }
      // The page at the visitor's address names it, so it can be anything.
      if (!isValidUrl(content.redirect)) {
        setErrorMessage(t(copy.noRedirect));
        setLoading(false);
        return;
      }

      window.location = content.redirect;
    } catch (e) {
      setErrorMessage(e.message);
    }

    setLoading(false);
  };

  return (
    <AuthPanel
      authenticated={authenticated}
      displayName={displayName}
      description={t(copy.description)}
      errorMessage={errorMessageText}
      learnTitle={t(copy.learnTitle)}
      learnContent={
        <>
          <p>{t(copy.learnDescription)}</p>
          <p>
            <a href="https://indieauth.net/#providers" target="_blank" rel="noreferrer">
              {t(copy.learnLink)}
            </a>
          </p>
        </>
      }
    >
      <label htmlFor="indieauth-domain">
        <span className={panelStyles.label}>{t(copy.domainLabel)}</span>
        <Input.Search
          id="indieauth-domain"
          size="large"
          prefix="https://"
          onChange={onChange}
          type="url"
          value={host}
          placeholder="yoursite.com"
          autoCapitalize="none"
          status={!valid && host.length > 0 ? 'error' : undefined}
          onSearch={submitButtonPressed}
          enterButton={
            <Button type="primary" disabled={!valid} loading={loading}>
              {t(copy.continueButton)}
            </Button>
          }
        />
      </label>
    </AuthPanel>
  );
};
