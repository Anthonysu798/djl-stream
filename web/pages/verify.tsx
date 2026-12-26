import { ReactElement } from 'react';
import { AuthFrame } from '../components/platform/account/AuthFrame/AuthFrame';
import { VerifyForm } from '../components/platform/account/forms/VerifyForm';
import { isolate } from '../components/platform/account/isolate';
import {
  useGoTo,
  useNextPath,
  useRequiredAccount,
} from '../components/platform/account/useAccountGuard';
import { usePlatformInfo } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Loader } from '../components/ui/Loader/Loader';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Account } = Localization.Platform;

export default function VerifyPage() {
  const { t } = useTranslation();
  const next = useNextPath();
  const info = usePlatformInfo();
  const account = useRequiredAccount();

  // Nothing to confirm, or not anymore.
  const isConfirmed = account?.emailVerified && !account.pendingEmail;
  const isDone = account && (isConfirmed || info?.emailEnabled === false);
  useGoTo(isDone && next);

  const isAsking = account && !isDone;
  return (
    <AuthFrame
      isPrivate
      title={t(Account.verifyTitle)}
      intro={
        isAsking && t(Account.codeSent, { email: isolate(account.pendingEmail ?? account.email) })
      }
    >
      {isAsking ? (
        <VerifyForm />
      ) : (
        <div style={{ marginBlock: '3rem' }}>
          <Loader />
        </div>
      )}
    </AuthFrame>
  );
}

VerifyPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="plain">{page}</PlatformLayout>;
};
