import { FC, FormEvent, useState } from 'react';
import { useAtomValue } from 'jotai';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { useSession } from '../../session';
import { looksLikeEmail } from '../emailForm';
import { FormProblem } from '../FormProblem';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { passwordStrength } from '../passwordStrength';
import { resetEmailAtom } from '../resetEmail';
import { useEnter } from '../useEnter';
import { useFirstFocus } from '../useFirstFocus';
import { useFormErrors } from '../useFormErrors';
import styles from './forms.module.scss';

const { Account, Errors } = Localization.Platform;

// Like "K7M2Q-9XTRB". The server does not mind small letters, spaces and dashes.
const CODE_LENGTH = 10;
const isWhole = (code: string) => code.replace(/[^a-z\d]/gi, '').length === CODE_LENGTH;

export const ResetForm: FC = () => {
  const { t } = useTranslation();
  const enter = useEnter();
  const { toast } = useToastStack();
  const { refresh } = useSession();
  // Empty for somebody who comes from the email.
  const sentTo = useAtomValue(resetEmailAtom);
  const { form, errors, show, fail, clear } = useFormErrors('email', 'code', 'password');
  const [email, setEmail] = useState(sentTo);
  const [code, setCode] = useState('');
  const [password, setPassword] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  useFirstFocus(form);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const { step, missing } = passwordStrength(password, [email]);
    const found: Parameters<typeof show>[0] = {};
    if (!email.trim()) found.email = t(Account.required);
    else if (!looksLikeEmail(email)) found.email = t(Errors.email_invalid);
    if (!code.trim()) found.code = t(Account.required);
    else if (!isWhole(code)) found.code = t(Errors.code_invalid);
    if (step < 2) found.password = t(missing ?? Account.required);
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      const session = await platformApi.resetPassword({
        email: email.trim(),
        code: code.trim(),
        password,
      });
      toast({ type: 'success', title: t(Account.passwordChanged) });
      // The page goes on by itself once somebody is signed in.
      enter(session);
      // The chat has a new token too.
      refresh();
    } catch (error) {
      fail(error);
      setIsBusy(false);
    }
  };

  return (
    <form ref={form} method="dialog" onSubmit={submit} noValidate>
      <FormProblem>{errors.form}</FormProblem>
      <Field label={t(Account.email)} error={errors.email}>
        {control => (
          <TextInput
            {...control}
            type="email"
            name="email"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            readOnly={Boolean(sentTo)}
            value={email}
            onChange={event => {
              setEmail(event.target.value);
              clear('email', 'form');
            }}
          />
        )}
      </Field>
      <Field label={t(Account.code)} error={errors.code}>
        {control => (
          <TextInput
            {...control}
            name="code"
            className={styles.code}
            autoComplete="one-time-code"
            autoCapitalize="characters"
            autoCorrect="off"
            spellCheck={false}
            required
            value={code}
            onChange={event => {
              setCode(event.target.value);
              clear('code', 'form');
            }}
          />
        )}
      </Field>
      <PasswordInput
        label={t(Account.newPassword)}
        value={password}
        error={errors.password}
        rateAgainst={[email]}
        onChange={value => {
          setPassword(value);
          clear('password', 'form');
        }}
      />
      <Button type="submit" variant="primary" size="large" block busy={isBusy}>
        {t(Account.changePassword)}
      </Button>
    </form>
  );
};
