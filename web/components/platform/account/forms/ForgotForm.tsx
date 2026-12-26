import { FC, FormEvent, useState } from 'react';
import { useRouter } from 'next/router';
import { useAtomValue, useSetAtom } from 'jotai';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { looksLikeEmail } from '../emailForm';
import { FormProblem } from '../FormProblem';
import { withNext } from '../nextPath';
import { useProof } from '../proof';
import { resetEmailAtom, typedEmailAtom } from '../resetEmail';
import { useNextPath } from '../useAccountGuard';
import { useFirstFocus } from '../useFirstFocus';
import { useFormErrors } from '../useFormErrors';
import styles from './forms.module.scss';

const { Account, Errors } = Localization.Platform;

export const ForgotForm: FC = () => {
  const { t } = useTranslation();
  const router = useRouter();
  const next = useNextPath();
  const typedEmail = useAtomValue(typedEmailAtom);
  const setResetEmail = useSetAtom(resetEmailAtom);
  const setTypedEmail = useSetAtom(typedEmailAtom);
  const { prepare, sendWithProof, isChecking } = useProof();
  const { form, errors, show, fail, clear } = useFormErrors('email');
  const [email, setEmail] = useState(typedEmail);
  const [isBusy, setIsBusy] = useState(false);
  useFirstFocus(form);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const address = email.trim();
    if (!looksLikeEmail(address)) {
      show({ email: t(address ? Errors.email_invalid : Account.required) });
      return;
    }
    setIsBusy(true);
    try {
      await sendWithProof(proof => platformApi.forgotPassword({ email: address, proof }));
      setResetEmail(address);
      // For whoever comes back for another code.
      setTypedEmail(address);
      router.push(withNext('/reset', next));
    } catch (error) {
      fail(error);
      setIsBusy(false);
      prepare();
    }
  };

  return (
    <form ref={form} method="dialog" onSubmit={submit} onInput={prepare} noValidate>
      <FormProblem>{errors.form}</FormProblem>
      <Field label={t(Account.email)} error={errors.email}>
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
            value={email}
            onChange={event => {
              setEmail(event.target.value);
              clear('email', 'form');
            }}
          />
        )}
      </Field>
      <Button type="submit" variant="primary" size="large" block busy={isBusy}>
        {t(Account.sendCode)}
      </Button>
      <p role="status" className={styles.status}>
        {isChecking && t(Account.checkingPerson)}
      </p>
    </form>
  );
};
