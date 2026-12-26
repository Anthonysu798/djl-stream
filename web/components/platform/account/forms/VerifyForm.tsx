import { FC, useState } from 'react';
import Link from 'next/link';
import { useAtomValue } from 'jotai';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { codeSentAtAtom } from '../codeSent';
import { useNextPath } from '../useAccountGuard';
import { ChangeEmailForm } from './ChangeEmailForm';
import { CodeForm } from './CodeForm';
import styles from './forms.module.scss';

const { Account } = Localization.Platform;

// Confirms the address after signing up. The page goes on by itself then.
export const VerifyForm: FC = () => {
  const { t } = useTranslation();
  const next = useNextPath();
  const sentAt = useAtomValue(codeSentAtAtom);
  const [isChanging, setIsChanging] = useState(false);

  if (isChanging) {
    const close = () => setIsChanging(false);
    return <ChangeEmailForm onCancel={close} onChanged={close} />;
  }

  return (
    <>
      <CodeForm sentAt={sentAt} />
      <div className={styles.ways}>
        <button type="button" onClick={() => setIsChanging(true)}>
          {t(Account.useOtherAddress)}
        </button>
        <Link href={next}>{t(Account.notNow)}</Link>
      </div>
    </>
  );
};
