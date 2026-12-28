import { FC, FormEvent, useEffect, useRef, useState } from 'react';
import { useSetAtom } from 'jotai';
import { Tick02Icon } from '@hugeicons/core-free-icons';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { Button } from '../../Button/Button';
import { Field, TextInput } from '../../Field/Field';
import { useSession } from '../../session';
import { codeSentAtAtom } from '../codeSent';
import { looksLikeEmail } from '../emailForm';
import { FormProblem } from '../FormProblem';
import { isolate } from '../isolate';
import { PasswordInput } from '../PasswordInput/PasswordInput';
import { passwordStrength } from '../passwordStrength';
import { useProof } from '../proof';
import { TextWithLinks } from '../TextWithLinks';
import { useFirstFocus } from '../useFirstFocus';
import { useFormErrors } from '../useFormErrors';
import { useUsernameCheck } from '../useUsernameCheck';
import styles from './forms.module.scss';

const { Account, Errors, Info, Shell } = Localization.Platform;

export const SignUpForm: FC = () => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { update } = useSession();
  const setCodeSentAt = useSetAtom(codeSentAtAtom);
  const { prepare, sendWithProof, isChecking } = useProof();
  const { form, errors, show, fail, clear } = useFormErrors(
    'email',
    'username',
    'password',
    'acceptTerms',
  );
  const [email, setEmail] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [acceptTerms, setAcceptTerms] = useState(false);
  const [website, setWebsite] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  const [site, setSite] = useState('');
  const check = useUsernameCheck(username);
  const personal = [username, email];

  const terms = useRef<HTMLInputElement>(null);
  useFirstFocus(form);

  useEffect(() => {
    // The address of the site is known in the browser only.
    setSite(window.location.host);
    // Somebody can be faster than a slow connection, see TextInput.
    setAcceptTerms(terms.current.checked);
  }, []);

  const problems = () => {
    const { step, missing } = passwordStrength(password, personal);
    const found: Parameters<typeof show>[0] = {};
    if (!email.trim()) found.email = t(Account.required);
    else if (!looksLikeEmail(email)) found.email = t(Errors.email_invalid);
    if (!username) found.username = t(Account.required);
    else if (check.problem) found.username = t(check.problem);
    else if (username.length < 3) found.username = t(Errors.username_invalid);
    if (!password) found.password = t(Account.required);
    else if (step === 1) found.password = t(missing);
    if (!acceptTerms) found.acceptTerms = t(Errors.terms_required);
    return found;
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const found = problems();
    show(found);
    if (Object.keys(found).length > 0) return;

    setIsBusy(true);
    try {
      const session = await sendWithProof(proof =>
        platformApi.signUp({
          email: email.trim(),
          username,
          password,
          acceptTerms,
          website,
          language: lang,
          proof,
        }),
      );
      setCodeSentAt(Date.now());
      // The page goes on by itself once somebody is signed in.
      update(session);
    } catch (error) {
      fail(error);
      setIsBusy(false);
      // The solution is used, whatever the answer was.
      prepare();
    }
  };

  const nameHint = {
    unknown: t(Errors.username_invalid),
    checking: t(Account.usernameChecking),
    available: t(Account.usernameAvailable, { address: isolate(`${site}/${username}`) }),
    refused: undefined,
  }[check.state];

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
            maxLength={254}
            value={email}
            onChange={event => {
              setEmail(event.target.value);
              clear('email', 'form');
            }}
          />
        )}
      </Field>
      <Field
        label={t(Account.username)}
        hint={nameHint}
        error={errors.username ?? (check.problem && t(check.problem))}
      >
        {control => (
          <TextInput
            {...control}
            name="username"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            maxLength={25}
            value={username}
            onChange={event => {
              setUsername(event.target.value.trim());
              clear('username', 'form');
            }}
            suffix={
              check.state === 'available' && (
                <Icon icon={Tick02Icon} size={20} className={styles.available} />
              )
            }
          />
        )}
      </Field>
      <PasswordInput
        label={t(Account.password)}
        value={password}
        error={errors.password}
        rateAgainst={personal}
        onChange={value => {
          setPassword(value);
          clear('password', 'form');
        }}
      />
      {/* Programs fill in every field they find. People never meet this one. */}
      <div className={styles.trap} aria-hidden="true">
        <label htmlFor="website">Website</label>
        <input
          id="website"
          name="website"
          type="text"
          tabIndex={-1}
          autoComplete="off"
          data-1p-ignore
          data-bwignore
          data-form-type="other"
          data-lpignore="true"
          value={website}
          onChange={event => setWebsite(event.target.value)}
        />
      </div>
      <div>
        <label className={styles.check}>
          <input
            ref={terms}
            type="checkbox"
            name="acceptTerms"
            checked={acceptTerms}
            aria-invalid={errors.acceptTerms ? true : undefined}
            aria-describedby={errors.acceptTerms ? 'terms-problem' : undefined}
            onChange={event => {
              setAcceptTerms(event.target.checked);
              clear('acceptTerms');
            }}
          />
          <span>
            <TextWithLinks
              text={t(Account.acceptTerms)}
              links={{ terms: '/legal/terms', guidelines: '/legal/guidelines' }}
            />
          </span>
        </label>
        <p className={styles.privacy}>
          <a href="/legal/privacy" target="_blank" rel="noopener noreferrer">
            {t(Info.privacyPolicy)}
          </a>
        </p>
        {errors.acceptTerms && (
          <p id="terms-problem" role="alert" className={styles.checkProblem}>
            {errors.acceptTerms}
          </p>
        )}
      </div>
      <Button type="submit" variant="primary" size="large" block busy={isBusy}>
        {t(Shell.signUp)}
      </Button>
      <p role="status" className={styles.status}>
        {isChecking && t(Account.checkingPerson)}
      </p>
    </form>
  );
};
