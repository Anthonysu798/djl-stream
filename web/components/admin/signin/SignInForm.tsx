import { FC, FormEvent, useId, useRef, useState } from 'react';
import { Button, Input, InputRef } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { signIn, SignInResult } from '../../../utils/adminSession';
import { Localization } from '../../../types/localization';
import { CopyButton } from '../../arc/copy-button/copy-button';
import { Disclosure } from '../ui/Disclosure';
import { Reveal } from '../ui/Reveal';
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

export const SignInForm: FC<SignInFormProps> = ({
  onSignedIn,
  onMood = () => {},
  submit = signIn,
}) => {
  const { t } = useTranslation();
  const id = useId();
  const input = useRef<InputRef>(null);
  const [password, setPassword] = useState('');
  const [problem, setProblem] = useState('');
  const [busy, setBusy] = useState(false);
  const [capsLock, setCapsLock] = useState(false);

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
    setProblem(t(result.type === 'wrongPassword' ? SignIn.wrongPassword : SignIn.unreachable));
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
        <label className={styles.label} htmlFor={`${id}-password`}>
          {t(SignIn.password)}
        </label>
        <Input.Password
          ref={input}
          id={`${id}-password`}
          name="password"
          size="large"
          autoComplete="current-password"
          enterKeyHint="go"
          // The page has one job, and this is it.
          autoFocus
          value={password}
          status={problem ? 'error' : undefined}
          aria-invalid={!!problem}
          aria-describedby={`${id}-problem ${id}-caps`}
          onChange={event => {
            setPassword(event.target.value);
            setProblem('');
            onMood(event.target.value ? 'ready' : 'idle');
          }}
          onKeyDown={event => setCapsLock(event.getModifierState('CapsLock'))}
          onKeyUp={event => setCapsLock(event.getModifierState('CapsLock'))}
          onBlur={() => setCapsLock(false)}
        />
        <Reveal open={!!problem}>
          <p className={styles.problem} id={`${id}-problem`} role="alert">
            {problem}
          </p>
        </Reveal>
        <Reveal open={capsLock && !problem}>
          <p className={styles.hint} id={`${id}-caps`}>
            {t(SignIn.capsLock)}
          </p>
        </Reveal>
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
