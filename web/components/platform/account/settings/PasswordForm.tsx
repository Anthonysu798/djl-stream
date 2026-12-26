import { FC, FormEvent, useEffect, useState } from 'react';
import { platformApi, PlatformApiError } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { useSession } from '../../session';
import { FormProblem } from '../FormProblem';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { passwordStrength } from '../passwordStrength';
import { useFormErrors } from '../useFormErrors';
import styles from '../forms/forms.module.scss';

const { Account, Errors } = Localization.Platform;

export type PasswordFormProps = { onChanged: () => void; onCancel: () => void };

export const PasswordForm: FC<PasswordFormProps> = ({ onChanged, onCancel }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { account, refresh } = useSession();
  const { form, errors, show, fail, clear } = useFormErrors('current', 'password');
  const [current, setCurrent] = useState('');
  const [password, setPassword] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  const personal = [account.username, account.email];

  // The button that opened it is gone.
  useEffect(() => form.current.querySelector<HTMLElement>('[name=current]')?.focus(), [form]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const { step, missing } = passwordStrength(password, personal);
    const found: Parameters<typeof show>[0] = {};
    if (!current) found.current = t(Account.required);
    if (step < 2) found.password = t(missing ?? Account.required);
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      await platformApi.changePassword({ current, password });
      toast({ type: 'success', title: t(Account.passwordChanged) });
      // The chat has a new token now.
      refresh();
      onChanged();
    } catch (error) {
      setIsBusy(false);
      // "password" is the new one here.
      if (error instanceof PlatformApiError && error.code === 'wrong_password') {
        show({ current: t(Errors.wrong_password) });
      } else {
        fail(error);
      }
    }
  };

  return (
    <form ref={form} onSubmit={submit} className={styles.form} noValidate>
      <FormProblem>{errors.form}</FormProblem>
      {/* Tells a password manager whose password this is. */}
      <input
        type="text"
        name="username"
        autoComplete="username"
        value={account.username}
        readOnly
        hidden
      />
      <PasswordInput
        name="current"
        label={t(Account.currentPassword)}
        value={current}
        error={errors.current}
        onChange={value => {
          setCurrent(value);
          clear('current', 'form');
        }}
      />
      <PasswordInput
        label={t(Account.newPassword)}
        value={password}
        error={errors.password}
        rateAgainst={personal}
        onChange={value => {
          setPassword(value);
          clear('password', 'form');
        }}
      />
      <div className={styles.buttons}>
        <Button type="submit" variant="primary" busy={isBusy}>
          {t(Account.changePassword)}
        </Button>
        <Button variant="quiet" onClick={onCancel}>
          {t(Account.cancel)}
        </Button>
      </div>
    </form>
  );
};
