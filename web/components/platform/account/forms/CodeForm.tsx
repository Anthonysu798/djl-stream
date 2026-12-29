import { FC, FormEvent, useEffect, useState } from 'react';
import { useSetAtom } from 'jotai';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useSelectedLanguage } from '../../../../utils/i18n';
import { intlLocale } from '../../../../utils/format';
import { useTranslation } from '../../../../utils/useTranslation';
import { useToastStack } from '../../../arc/toast-stack/toast-stack';
import { Button } from '../../Button/Button';
import { Field } from '../../Field/Field';
import { useSession } from '../../session';
import { CODE_LENGTH, CodeInput } from '../CodeInput/CodeInput';
import { codeSentAtAtom } from '../codeSent';
import { FormProblem } from '../FormProblem';
import { useCountdown } from '../useCountdown';
import { useFirstFocus } from '../useFirstFocus';
import { useFormErrors } from '../useFormErrors';
import styles from './forms.module.scss';

const { Account } = Localization.Platform;

// The server sends one code a minute.
const CODE_PAUSE = 60_000;

// When to ask whether the mail server took the code, which says until when there is
// time to confirm. A slow one can take a while.
const LOOK_AGAIN = [3_000, 15_000];

export type CodeFormProps = {
  // When the last code was sent, if that was not a moment ago.
  sentAt?: number;
  onConfirmed?: () => void;
};

// Takes the code that was sent to an email address, and confirms the address
// with it.
export const CodeForm: FC<CodeFormProps> = ({ sentAt, onConfirmed }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const { account, refresh, update } = useSession();
  const isUnconfirmed = account?.emailVerified === false;
  const { toast } = useToastStack();
  const { form, errors, fail, clear } = useFormErrors('code');
  const setCodeSentAt = useSetAtom(codeSentAtAtom);
  const [pausedAt, setPausedAt] = useState(() => sentAt ?? Date.now());
  const { left, text: timeLeft } = useCountdown(pausedAt + CODE_PAUSE);
  const [code, setCode] = useState('');
  const [isBusy, setIsBusy] = useState(false);
  const [isSending, setIsSending] = useState(false);
  // The code is fine as far as anybody knows, but it did not get there.
  const isUnsent = Boolean(errors.form) && code.length === CODE_LENGTH;

  useFirstFocus(form, true);

  useEffect(() => {
    if (!isUnconfirmed || isBusy) return undefined;
    const timers = LOOK_AGAIN.map(wait => setTimeout(refresh, wait));
    return () => timers.forEach(clearTimeout);
  }, [isUnconfirmed, isBusy, pausedAt, refresh]);

  const verify = async (complete: string) => {
    setIsBusy(true);
    try {
      const session = await platformApi.verifyEmail({ code: complete });
      toast({ type: 'success', title: t(Account.emailConfirmed) });
      update(session);
      onConfirmed?.();
    } catch (error) {
      fail(error);
    }
    setIsBusy(false);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (isUnsent && !isBusy) verify(code);
  };

  const sendAgain = async () => {
    if (isSending) return;
    clear('code', 'form');
    setCode('');
    setIsSending(true);
    try {
      await platformApi.resendVerification();
      setPausedAt(Date.now());
      setCodeSentAt(Date.now());
      toast({ type: 'success', title: t(Account.newCodeSent) });
    } catch (error) {
      fail(error);
    }
    setIsSending(false);
  };

  return (
    <form ref={form} className={styles.form} onSubmit={submit} noValidate aria-busy={isBusy}>
      <FormProblem>{errors.form}</FormProblem>
      <Field
        label={t(Account.code)}
        error={errors.code}
        hint={isBusy && t(Account.usernameChecking)}
      >
        {control => (
          <CodeInput
            {...control}
            value={code}
            readOnly={isBusy}
            onChange={value => {
              setCode(value);
              clear('code', 'form');
            }}
            onComplete={verify}
          />
        )}
      </Field>
      {isUnsent && (
        <Button type="submit" size="large" busy={isBusy}>
          {t(Account.tryAgain)}
        </Button>
      )}
      <button
        type="button"
        className={styles.again}
        disabled={left > 0}
        aria-busy={isSending || undefined}
        onClick={sendAgain}
      >
        {left > 0 ? t(Account.sendNewCodeIn, { time: timeLeft }) : t(Account.sendNewCode)}
      </button>
      {account?.confirmBy && (
        <p className={styles.deadline}>
          {t(Account.confirmBy, {
            date: new Intl.DateTimeFormat(intlLocale(lang), { dateStyle: 'long' }).format(
              new Date(account.confirmBy),
            ),
          })}
        </p>
      )}
    </form>
  );
};
