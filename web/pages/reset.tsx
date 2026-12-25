import { ReactElement } from 'react';
import Link from 'next/link';
import { useAtomValue } from 'jotai';
import { AuthFrame } from '../components/platform/account/AuthFrame/AuthFrame';
import { ResetForm } from '../components/platform/account/forms/ResetForm';
import { isolate } from '../components/platform/account/isolate';
import { withNext } from '../components/platform/account/nextPath';
import { resetEmailAtom } from '../components/platform/account/resetEmail';
import { useGoTo, useNextPath } from '../components/platform/account/useAccountGuard';
import { useSession } from '../components/platform/session';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Account } = Localization.Platform;

export default function ResetPage() {
  const { t } = useTranslation();
  const next = useNextPath();
  const { account } = useSession();
  const sentTo = useAtomValue(resetEmailAtom);

  // A new password signs in.
  useGoTo(account && next);

  return (
    <AuthFrame
      isPrivate
      title={t(Account.resetTitle)}
      intro={sentTo && t(Account.resetSent, { email: isolate(sentTo) })}
      footer={<Link href={withNext('/forgot', next)}>{t(Account.sendNewCode)}</Link>}
    >
      <ResetForm />
    </AuthFrame>
  );
}

ResetPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout frame="plain">{page}</PlatformLayout>;
};
