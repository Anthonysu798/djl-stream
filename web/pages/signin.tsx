import { ReactElement } from 'react';
import Link from 'next/link';
import { AuthFrame } from '../components/platform/account/AuthFrame/AuthFrame';
import { SignInForm } from '../components/platform/account/forms/SignInForm';
import { withNext } from '../components/platform/account/nextPath';
import { useGoTo, useNextPath } from '../components/platform/account/useAccountGuard';
import { usePlatformInfo, useSession } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Account, Shell } = Localization.Platform;

export default function SignInPage() {
  const { t } = useTranslation();
  const next = useNextPath();
  const info = usePlatformInfo();
  const { account } = useSession();

  // After signing in, and for somebody who already is.
  useGoTo(account && next);

  return (
    <AuthFrame
      title={t(Shell.signIn)}
      footer={
        info?.signupsOpen !== false && (
          <>
            <span>{t(Account.noAccount)}</span>
            <Link href={withNext('/signup', next)}>{t(Account.signUpTitle)}</Link>
          </>
        )
      }
    >
      <SignInForm />
    </AuthFrame>
  );
}

SignInPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="plain">{page}</PlatformLayout>;
};
