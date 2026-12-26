import { FC, ReactNode, useState } from 'react';
import { Button } from 'antd';
import { useSelectedLanguage } from '../../../utils/i18n';
import { textDirection } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import type { AuthorizeRequest } from '../../../utils/authorizeRequest';
import { Localization } from '../../../types/localization';
import { BrandMark } from '../../common/BrandMark/BrandMark';
import { DotField } from '../../ui/DotField/DotField';
import { LinkButton } from '../ui/LinkButton';
import styles from './ConsentScreen.module.scss';

export type ConsentScreenProps = {
  // Null for a request that cannot be approved.
  request: AuthorizeRequest | null;
  serverName: string;
  // Empty until the admin has set one. Undefined while it is loading.
  serverUrl?: string;
  // The two above could not be loaded.
  loadFailed?: boolean;
  // Settles once the browser is on its way back, and rejects when the answer
  // did not arrive.
  onAnswer: (allow: boolean) => Promise<void>;
};

const { Authorize } = Localization.Admin;

const Frame: FC<{ children: ReactNode }> = ({ children }) => {
  const { lang } = useSelectedLanguage();
  return (
    <div className={styles.screen} dir={textDirection(lang)}>
      <DotField />
      <BrandMark size={36} withName className={styles.brand} />
      <main className={styles.panel}>{children}</main>
    </div>
  );
};

export const ConsentScreen: FC<ConsentScreenProps> = ({
  request,
  serverName,
  serverUrl,
  loadFailed = false,
  onAnswer,
}) => {
  const { t } = useTranslation();
  const [sending, setSending] = useState<'allow' | 'cancel'>();
  const [failed, setFailed] = useState(false);

  if (!request) {
    return (
      <Frame>
        <h1>{t(Authorize.invalidTitle)}</h1>
        <p className={styles.lead}>{t(Authorize.invalidLead)}</p>
        <div className={styles.actions}>
          <LinkButton href="/admin/">{t(Authorize.backToAdmin)}</LinkButton>
        </div>
      </Frame>
    );
  }

  const answer = async (allow: boolean) => {
    setSending(allow ? 'allow' : 'cancel');
    setFailed(false);
    try {
      await onAnswer(allow);
    } catch {
      setSending(undefined);
      setFailed(true);
    }
  };

  const noAddress = serverUrl === '';

  return (
    <Frame>
      <h1>{t(Authorize.title, { site: request.site })}</h1>
      <p className={styles.lead}>{t(Authorize.lead)}</p>
      <dl className={styles.facts}>
        <div>
          <dt>{t(Authorize.address)}</dt>
          <dd>{serverUrl || '-'}</dd>
        </div>
        <div>
          <dt>{t(Authorize.name)}</dt>
          <dd className={styles.identity}>
            <img src="/logo" alt="" />
            <span>{serverName}</span>
          </dd>
        </div>
      </dl>
      <p className={styles.note}>
        {noAddress ? (
          <>
            {t(Authorize.noAddress)}{' '}
            <a href="/admin/config/general/">{t(Authorize.openSettings)}</a>
          </>
        ) : (
          t(Authorize.limits)
        )}
      </p>
      <p className={styles.problem} role="alert">
        {failed && t(Authorize.failed)}
        {loadFailed && t(Authorize.loadFailed)}
      </p>
      <div className={styles.actions}>
        <Button
          size="large"
          autoInsertSpace={false}
          disabled={sending === 'allow'}
          loading={sending === 'cancel'}
          onClick={() => answer(false)}
        >
          {t(Authorize.cancel)}
        </Button>
        <Button
          type="primary"
          size="large"
          autoInsertSpace={false}
          disabled={!serverUrl || sending === 'cancel'}
          loading={sending === 'allow'}
          onClick={() => answer(true)}
        >
          {t(Authorize.allow)}
        </Button>
      </div>
    </Frame>
  );
};
