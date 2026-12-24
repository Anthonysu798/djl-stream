import { FC, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { SIGNED_OUT_EVENT } from '../../../utils/apis';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Localization } from '../../../types/localization';
import { Modal } from '../../ui/Modal/Modal';
import { SignInForm, SignInFormProps } from './SignInForm';
import styles from './SignedOutDialog.module.scss';

const { SignIn } = Localization.Admin;

export type SignedOutDialogProps = Pick<SignInFormProps, 'submit'>;

// Shown over the page when the session ends, so unsaved work is still there
// after signing in again.
export const SignedOutDialog: FC<SignedOutDialogProps> = ({ submit }) => {
  const { t } = useTranslation();
  const { versionNumber } = useContext(ServerStatusContext);
  const [open, setOpen] = useState(false);

  useEffect(() => {
    const show = () => setOpen(true);
    window.addEventListener(SIGNED_OUT_EVENT, show);
    return () => window.removeEventListener(SIGNED_OUT_EVENT, show);
  }, []);

  const onSignedIn = () => {
    // Nothing had loaded yet, so there is nothing to go back to.
    if (versionNumber === '0.0.0') window.location.reload();
    else setOpen(false);
  };

  return (
    // Above any dialog that was open when the session ended.
    <Modal title={t(SignIn.endedTitle)} open={open} keyboard={false} width="420px" zIndex={2000}>
      <p className={styles.lead}>{t(SignIn.endedLead)}</p>
      <SignInForm onSignedIn={onSignedIn} submit={submit} />
    </Modal>
  );
};
