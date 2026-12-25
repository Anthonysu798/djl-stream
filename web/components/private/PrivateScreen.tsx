import { FC, FormEvent, useRef, useState } from 'react';
import { Button, InputRef } from 'antd';
import { useSelectedLanguage } from '../../utils/i18n';
import { textDirection } from '../../utils/format';
import type { PrivateSignInResult } from '../../utils/privateStream';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { DotField } from '../ui/DotField/DotField';
import { LiveBadge } from '../ui/LiveBadge/LiveBadge';
import { PasswordField } from '../ui/PasswordField/PasswordField';
import styles from './PrivateScreen.module.scss';

// Something that went wrong before or after the password itself: a guest link
// that was replaced, or a browser that did not keep the sign-in.
export type PrivateNotice = 'linkEnded' | 'notRemembered';

export type PrivateScreenProps = {
  // Empty when the server could not be asked.
  serverName: string;
  // Absent when the owner does not show it.
  online?: boolean;
  notice?: PrivateNotice;
  // Shown inside another website.
  embedded?: boolean;
  onSubmit: (password: string) => Promise<PrivateSignInResult>;
};

const { Private } = Localization.Frontend;

const problems: Record<Exclude<PrivateSignInResult, 'ok'>, string> = {
  wrong: Private.wrong,
  tooMany: Private.tooMany,
  unreachable: Private.unreachable,
};

// Asks for the password of a private stream. It shows whose stream this is, and
// nothing about what goes on in it that the owner has not chosen to show.
export const PrivateScreen: FC<PrivateScreenProps> = ({
  serverName,
  online,
  notice,
  embedded = false,
  onSubmit,
}) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const input = useRef<InputRef>(null);
  const [password, setPassword] = useState('');
  const [problem, setProblem] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    if (!password.trim()) {
      setProblem(t(Private.empty));
      input.current?.focus();
      return;
    }
    setBusy(true);
    setProblem('');
    const result = await onSubmit(password);
    setBusy(false);
    if (result === 'ok') return;
    setProblem(t(problems[result]));
    input.current?.focus({ cursor: 'all' });
  };

  return (
    <div className={styles.screen} dir={textDirection(lang)}>
      <DotField />
      <main className={styles.panel}>
        <header className={styles.header}>
          <img src="/logo" alt="" className={styles.logo} />
          <div className={styles.heading}>
            <h1>{serverName || t(Private.title)}</h1>
            {online !== undefined && <LiveBadge online={online} />}
          </div>
        </header>
        <p className={styles.lead}>{t(Private.lead)}</p>
        {notice && (
          <p className={styles.notice} role="alert">
            {t(notice === 'linkEnded' ? Private.linkEnded : Private.notRemembered)}{' '}
            {notice === 'notRemembered' && embedded && (
              <a href="/" target="_blank" rel="noopener">
                {t(Private.openInTab)}
              </a>
            )}
          </p>
        )}
        <form onSubmit={submit} noValidate>
          <PasswordField
            ref={input}
            label={t(Private.password)}
            value={password}
            problem={problem}
            capsLockHint={t(Private.capsLock)}
            // An embed must not pull the page around it to itself.
            autoFocus={!embedded}
            onChange={value => {
              setPassword(value);
              setProblem('');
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
            {t(busy ? Private.checking : Private.watch)}
          </Button>
        </form>
      </main>
    </div>
  );
};
