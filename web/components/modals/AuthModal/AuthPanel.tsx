import { Alert, Collapse } from 'antd';
import { FC, ReactNode } from 'react';
import { useTranslation } from 'next-export-i18n';
import { Localization } from '../../../types/localization';
import styles from './AuthPanel.module.scss';

const copy = Localization.Frontend.AuthModal;

export type AuthPanelProps = {
  authenticated: boolean;
  displayName: string;
  description: string;
  errorMessage?: string;
  learnTitle: string;
  learnContent: ReactNode;
  children: ReactNode;
};

// The frame both ways of authenticating share: who you are now, what this does,
// the step to take, and where to read more.
export const AuthPanel: FC<AuthPanelProps> = ({
  authenticated,
  displayName,
  description,
  errorMessage,
  learnTitle,
  learnContent,
  children,
}) => {
  const { t } = useTranslation();
  return (
    <div className={styles.panel}>
      <p className={styles.description}>
        {authenticated ? t(copy.alreadyAuthenticated) : description}{' '}
        <span className={styles.identity}>
          {t(copy.chattingAs)} <strong>{displayName}</strong>.
        </span>
      </p>
      {errorMessage && (
        <Alert title={t(copy.errorTitle)} description={errorMessage} type="error" showIcon />
      )}
      {children}
      <div className={styles.more}>
        <Collapse
          ghost
          size="small"
          items={[{ key: 'learn', label: learnTitle, children: learnContent }]}
        />
        <p className={styles.privacy}>{t(copy.privacyNote)}</p>
      </div>
    </div>
  );
};
