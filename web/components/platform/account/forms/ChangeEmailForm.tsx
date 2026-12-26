import { FC, FormEvent, useState } from 'react';
import { useSetAtom } from 'jotai';
import { platformApi, PlatformApiError } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { codeSentAtAtom } from '../codeSent';
import { looksLikeEmail } from '../emailForm';
import { FormProblem } from '../FormProblem';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { useAccountUpdate } from '../useAccountUpdate';
import { useFormErrors } from '../useFormErrors';
import styles from './forms.module.scss';

const { Account, Errors } = Localization.Platform;

export type ChangeEmailFormProps = { onChanged: () => void; onCancel: () => void };

export const ChangeEmailForm: FC<ChangeEmailFormProps> = ({ onChanged, onCancel }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { updateAccount } = useAccountUpdate();
  const setCodeSentAt = useSetAtom(codeSentAtAtom);
  const { form, errors, show, fail, clear } = useFormErrors('email', 'password');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [isBusy, setIsBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const found: Parameters<typeof show>[0] = {};
    if (!email.trim()) found.email = t(Account.required);
    else if (!looksLikeEmail(email)) found.email = t(Errors.email_invalid);
    if (!password) found.password = t(Account.required);
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      const account = await platformApi.changeEmail({ email: email.trim(), password });
      updateAccount(account);
      setCodeSentAt(Date.now());
      // A confirmed address stays until the new one is confirmed too.
      if (!account.pendingEmail) toast({ type: 'success', title: t(Account.emailChanged) });
      onChanged();
    } catch (error) {
      setIsBusy(false);
      // The server calls it by another name for some requests.
      if (error instanceof PlatformApiError && error.code === 'wrong_password') {
        show({ password: t(Errors.wrong_password) });
      } else {
        fail(error);
      }
    }
  };

  return (
    <form ref={form} onSubmit={submit} className={styles.form} noValidate>
      <FormProblem>{errors.form}</FormProblem>
      <Field label={t(Account.newEmail)} error={errors.email}>
        {control => (
          <TextInput
            {...control}
            type="email"
            name="email"
            autoComplete="email"
            inputMode="email"
            autoCapitalize="none"
            spellCheck={false}
            required
            autoFocus
            maxLength={254}
            value={email}
            onChange={event => {
              setEmail(event.target.value);
              clear('email', 'form');
            }}
          />
        )}
      </Field>
      <PasswordInput
        label={t(Account.password)}
        value={password}
        error={errors.password}
        onChange={value => {
          setPassword(value);
          clear('password', 'form');
        }}
      />
      <div className={styles.buttons}>
        <Button type="submit" variant="primary" busy={isBusy}>
          {t(Account.changeEmail)}
        </Button>
        <Button variant="quiet" onClick={onCancel}>
          {t(Account.cancel)}
        </Button>
      </div>
    </form>
  );
};
