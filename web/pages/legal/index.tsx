import { ReactElement } from 'react';
import { LegalIndex } from '../../components/platform/info/LegalIndex';
import { PageHead } from '../../components/platform/info/PageHead';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';
import { Localization } from '../../types/localization';
import { useTranslation } from '../../utils/useTranslation';

export default function LegalIndexPage() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Localization.Platform.Info.legal)} />
      <LegalIndex />
    </>
  );
}

LegalIndexPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
