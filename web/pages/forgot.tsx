import { ReactElement } from 'react';
import Link from 'next/link';
import { AuthFrame } from '../components/platform/account/AuthFrame/AuthFrame';
import { ForgotForm } from '../components/platform/account/forms/ForgotForm';
import { withNext } from '../components/platform/account/nextPath';
import { useNextPath } from '../components/platform/account/useAccountGuard';
import { usePlatformInfo } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Account } = Localization.Platform;

export default function ForgotPage() {
  const { t } = useTranslation();
  const next = useNextPath();
  const canSend = usePlatformInfo()?.emailEnabled !== false;

  return (
    <AuthFrame
      title={t(canSend ? Account.forgotPassword : Account.noEmailTitle)}
      intro={t(canSend ? Account.forgotText : Account.noEmailText)}
      footer={<Link href={withNext('/signin', next)}>{t(Account.backToSignIn)}</Link>}
    >
      {canSend && <ForgotForm />}
    </AuthFrame>
  );
}

ForgotPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="plain">{page}</PlatformLayout>;
};
