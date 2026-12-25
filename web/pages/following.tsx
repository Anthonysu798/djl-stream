import { ReactElement } from 'react';
import { FollowingPage } from '../components/platform/discover/FollowingPage/FollowingPage';
import { PageHead } from '../components/platform/info/PageHead';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

export default function Following() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Localization.Platform.Shell.following)} />
      <FollowingPage />
    </>
  );
}

Following.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
