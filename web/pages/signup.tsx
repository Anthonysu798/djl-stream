import { ReactElement } from 'react';
import Link from 'next/link';
import { AuthFrame } from '../components/platform/account/AuthFrame/AuthFrame';
import { SignUpForm } from '../components/platform/account/forms/SignUpForm';
import { withNext } from '../components/platform/account/nextPath';
import { useGoTo, useNextPath } from '../components/platform/account/useAccountGuard';
import { Button } from '../components/platform/Button/Button';
import { usePlatformInfo, useSession } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Account, Shell } = Localization.Platform;

export default function SignUpPage() {
  const { t } = useTranslation();
  const next = useNextPath();
  const info = usePlatformInfo();
  const { account } = useSession();

  // After signing up, and for somebody who already has an account.
  const hasToConfirm = account && !account.emailVerified && info?.emailEnabled;
  useGoTo(account && (hasToConfirm ? withNext('/verify', next) : next));

  const footer = (
    <>
      <span>{t(Account.haveAccount)}</span>
      <Link href={withNext('/signin', next)}>{t(Shell.signIn)}</Link>
    </>
  );

  if (info?.signupsOpen === false && !account) {
    return (
      <AuthFrame title={t(Account.closedTitle)} intro={t(Account.closedText)} footer={footer}>
        <div style={{ marginBlock: '1.5rem' }}>
          <Button href="/browse" variant="primary" size="large">
            {t(Account.browseChannels)}
          </Button>
        </div>
      </AuthFrame>
    );
  }

  return (
    <AuthFrame title={t(Account.signUpTitle)} footer={footer}>
      <SignUpForm />
    </AuthFrame>
  );
}

SignUpPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="plain">{page}</PlatformLayout>;
};
