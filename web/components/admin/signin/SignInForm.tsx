import { FC, FormEvent, useRef, useState } from 'react';
import { Button, InputRef } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { signIn, SignInResult } from '../../../utils/adminSession';
import { Localization } from '../../../types/localization';
import { CopyButton } from '../../arc/copy-button/copy-button';
import { PasswordField } from '../../ui/PasswordField/PasswordField';
import { Disclosure } from '../ui/Disclosure';
import styles from './SignInForm.module.scss';

export type SignInMood = 'idle' | 'ready' | 'checking' | 'wrong' | 'done';

export type SignInFormProps = {
  onSignedIn: () => void;
  onMood?: (mood: SignInMood) => void;
  // Replaced in stories, which have no server.
  submit?: (password: string) => Promise<SignInResult>;
};

const RESET_COMMAND = './djl-stream -adminpassword "your new password"';

const { SignIn } = Localization.Admin;

const PROBLEMS = {
  wrongPassword: SignIn.wrongPassword,
  tooMany: Localization.Platform.Errors.too_many_attempts,
  unreachable: SignIn.unreachable,
};

export const SignInForm: FC<SignInFormProps> = ({
  onSignedIn,
  onMood = () => {},
  submit = signIn,
}) => {
  const { t } = useTranslation();
  const input = useRef<InputRef>(null);
  const [password, setPassword] = useState('');
  const [problem, setProblem] = useState('');
  const [busy, setBusy] = useState(false);

  const onSubmit = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    if (!password) {
      setProblem(t(SignIn.empty));
      input.current?.focus();
      return;
    }
    setBusy(true);
    setProblem('');
    onMood('checking');
    const result = await submit(password);
    if (result.type === 'ok') {
      // Stays busy: the page is about to change.
      onMood('done');
      onSignedIn();
      return;
    }
    setBusy(false);
    setProblem(t(PROBLEMS[result.type]));
    onMood('wrong');
    input.current?.focus({ cursor: 'all' });
  };

  return (
    <div className={styles.root}>
      <form onSubmit={onSubmit} noValidate>
        {/* There is one account. Password managers still want its name. */}
        <input
          className={styles.account}
          type="text"
          name="username"
          autoComplete="username"
          value="admin"
          readOnly
          tabIndex={-1}
          aria-hidden="true"
        />
        <PasswordField
          ref={input}
          label={t(SignIn.password)}
          value={password}
          problem={problem}
          capsLockHint={t(SignIn.capsLock)}
          // The page has one job, and this is it.
          autoFocus
          onChange={value => {
            setPassword(value);
            setProblem('');
            onMood(value ? 'ready' : 'idle');
          }}
        />
        <Button
          type="primary"
          htmlType="submit"
          size="large"
          block
          autoInsertSpace={false}
          loading={busy}
          className={styles.submit}
        >
          {t(busy ? SignIn.signingIn : SignIn.signIn)}
        </Button>
      </form>
      <Disclosure plain title={t(SignIn.forgot)}>
        <p className={styles.help}>{t(SignIn.forgotHelp)}</p>
        <div className={styles.command}>
          <code dir="ltr">{RESET_COMMAND}</code>
          <CopyButton
            iconOnly
            variant="plain"
            value={RESET_COMMAND}
            label={t(SignIn.copyCommand)}
          />
        </div>
      </Disclosure>
    </div>
  );
};
