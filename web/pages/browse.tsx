import { ReactElement } from 'react';
import { BrowsePage } from '../components/platform/discover/BrowsePage/BrowsePage';
import { PageHead } from '../components/platform/info/PageHead';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

export default function Browse() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Localization.Platform.Shell.browse)} />
      <BrowsePage />
    </>
  );
}

Browse.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
