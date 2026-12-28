import { FC, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { DeleteDialog } from './DeleteDialog';
import { EmailSetting } from './EmailSetting';
import { ExportSetting } from './ExportSetting';
import { PasswordForm } from './PasswordForm';
import { SessionList } from './SessionList';
import { SettingsRow } from './SettingsFrame';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

export const SecuritySettings: FC = () => {
  const { t } = useTranslation();
  const [isChangingPassword, setIsChangingPassword] = useState(false);
  const passwordButton = useRef<HTMLButtonElement>(null);
  // Counts the password changes. Each one ends the other sessions.
  const [changes, setChanges] = useState(0);
  const [isDeleting, setIsDeleting] = useState(false);

  // The focus goes back to the button that takes the place of the form.
  const closePassword = () => {
    flushSync(() => setIsChangingPassword(false));
    passwordButton.current.focus();
  };

  return (
    <>
      <EmailSetting />
      <SettingsRow title={t(Account.password)} help={t(Account.passwordHelp)}>
        {isChangingPassword ? (
          <PasswordForm
            onCancel={closePassword}
            onChanged={() => {
              closePassword();
              setChanges(changes + 1);
            }}
          />
        ) : (
          <div className={styles.end}>
            <Button ref={passwordButton} size="small" onClick={() => setIsChangingPassword(true)}>
              {t(Account.changePassword)}
            </Button>
          </div>
        )}
      </SettingsRow>
      <SettingsRow wide title={t(Account.sessions)} help={t(Account.sessionsHelp)}>
        <SessionList key={changes} />
      </SettingsRow>
      <ExportSetting />
      <SettingsRow title={t(Account.deleteAccount)} help={t(Account.deleteHelp)}>
        <div className={styles.end}>
          <Button size="small" variant="danger" onClick={() => setIsDeleting(true)}>
            {t(Account.deleteAccount)}
          </Button>
        </div>
      </SettingsRow>
      {isDeleting && <DeleteDialog onClose={() => setIsDeleting(false)} />}
    </>
  );
};
