import { FC, useRef, useState } from 'react';
import { flushSync } from 'react-dom';
import { AlertCircleIcon, Tick02Icon } from '@hugeicons/core-free-icons';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Icon } from '../../../ui/Icon/Icon';
import { Button } from '../../Button/Button';
import { errorKey } from '../../errors';
import { usePlatformInfo, useSession } from '../../session';
import { ChangeEmailForm } from '../forms/ChangeEmailForm';
import { CodeForm } from '../forms/CodeForm';
import { isolate } from '../isolate';
import { SettingsRow } from './SettingsFrame';
import styles from './settings.module.scss';

const { Account } = Localization.Platform;

// The address, whether it is confirmed, and the ways to change that.
export const EmailSetting: FC = () => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { account } = useSession();
  // Without email there is nothing to confirm.
  const canConfirm = usePlatformInfo()?.emailEnabled === true;
  const [open, setOpen] = useState<'change' | 'code'>();
  const [isSending, setIsSending] = useState(false);
  const changeButton = useRef<HTMLButtonElement>(null);
  const { email, emailVerified, pendingEmail } = account;
  const isWaiting = canConfirm && (Boolean(pendingEmail) || !emailVerified);

  // The focus goes to the button that is there again.
  const close = () => {
    flushSync(() => setOpen(undefined));
    changeButton.current.focus();
  };

  const sendCode = async () => {
    setIsSending(true);
    try {
      await platformApi.resendVerification();
      setOpen('code');
    } catch (error) {
      toast({ type: 'error', title: t(errorKey(error)) });
    }
    setIsSending(false);
  };

  return (
    <SettingsRow title={t(Account.email)}>
      <div className={styles.line}>
        <div className={styles.value}>
          <bdi>{email}</bdi>
          {canConfirm && (
            <span className={styles.state} data-good={emailVerified || undefined}>
              <Icon icon={emailVerified ? Tick02Icon : AlertCircleIcon} size={16} />
              {t(emailVerified ? Account.confirmed : Account.notConfirmed)}
            </span>
          )}
        </div>
        {open !== 'change' && (
          <Button ref={changeButton} size="small" onClick={() => setOpen('change')}>
            {t(Account.changeEmail)}
          </Button>
        )}
      </div>
      {isWaiting && open !== 'change' && (
        <div className={styles.waiting}>
          {pendingEmail && <p>{t(Account.waitingFor, { email: isolate(pendingEmail) })}</p>}
          {open === 'code' ? (
            <CodeForm onConfirmed={close} />
          ) : (
            <Button size="small" busy={isSending} onClick={sendCode}>
              {t(Account.sendCode)}
            </Button>
          )}
        </div>
      )}
      {open === 'change' && (
        <ChangeEmailForm
          onCancel={close}
          // The server has sent the code already.
          onChanged={() => (canConfirm ? setOpen('code') : close())}
        />
      )}
    </SettingsRow>
  );
};
