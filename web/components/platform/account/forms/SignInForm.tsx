import { FC, FormEvent, useRef, useState } from 'react';
import Link from 'next/link';
import { useSetAtom } from 'jotai';
import { ProofSolution } from '../../../../interfaces/platform';
import { platformApi, PlatformApiError } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { looksLikeEmail } from '../emailForm';
import { FormProblem } from '../FormProblem';
import { useNextPath } from '../useAccountGuard';
import { withNext } from '../nextPath';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { useProof } from '../proof';
import { typedEmailAtom } from '../resetEmail';
import { useEnter } from '../useEnter';
import { useFirstFocus } from '../useFirstFocus';
import { useFormErrors } from '../useFormErrors';
import styles from './forms.module.scss';

const { Account, Shell } = Localization.Platform;

export const SignInForm: FC = () => {
  const { t } = useTranslation();
  const enter = useEnter();
  const next = useNextPath();
  const setTypedEmail = useSetAtom(typedEmailAtom);
  const { prepare, sendWithProof, isChecking } = useProof();
  const { form, errors, show, fail, clear } = useFormErrors('login', 'password');
  const [login, setLogin] = useState('');
  const [password, setPassword] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  // After some wrong passwords every attempt takes a proof of work.
  const needsProof = useRef(false);
  useFirstFocus(form);

  const signIn = async () => {
    const send = (proof?: ProofSolution) =>
      platformApi.signIn({ login: login.trim(), password, proof });
    if (!needsProof.current) {
      try {
        return await send();
      } catch (error) {
        if (!(error instanceof PlatformApiError) || error.code !== 'proof_required') throw error;
        needsProof.current = true;
      }
    }
    return sendWithProof(send);
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const found: Parameters<typeof show>[0] = {};
    if (!login.trim()) found.login = t(Account.required);
    if (!password) found.password = t(Account.required);
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      // The page goes on by itself once somebody is signed in.
      enter(await signIn());
    } catch (error) {
      fail(error);
      setIsBusy(false);
      // The password is what most people mistype.
      form.current?.querySelector<HTMLInputElement>('[name=password]')?.select();
      if (needsProof.current) prepare();
    }
  };

  return (
    <form ref={form} method="dialog" onSubmit={submit} noValidate>
      <FormProblem>{errors.form}</FormProblem>
      <Field label={t(Account.login)} error={errors.login}>
        {control => (
          <TextInput
            {...control}
            name="username"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            value={login}
            onChange={event => {
              setLogin(event.target.value);
              clear('login', 'form');
            }}
          />
        )}
      </Field>
      <PasswordInput
        label={t(Account.password)}
        aside={
          <Link
            href={withNext('/forgot', next)}
            onClick={() => setTypedEmail(looksLikeEmail(login) ? login.trim() : '')}
          >
            {t(Account.forgotPassword)}
          </Link>
        }
        value={password}
        error={errors.password}
        onChange={value => {
          setPassword(value);
          clear('password', 'form');
        }}
      />
      <Button type="submit" variant="primary" size="large" block busy={isBusy}>
        {t(Shell.signIn)}
      </Button>
      <p role="status" className={styles.status}>
        {isChecking && t(Account.checkingPerson)}
      </p>
    </form>
  );
};
