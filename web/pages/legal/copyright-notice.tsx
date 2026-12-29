import { ReactElement } from 'react';
import { CopyrightNoticePage } from '../../components/platform/copyright/CopyrightNoticePage';
import { PageHead } from '../../components/platform/info/PageHead';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';
import { Localization } from '../../types/localization';
import { useTranslation } from '../../utils/useTranslation';

const { Copyright } = Localization.Platform;

export default function CopyrightNoticeRoute() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Copyright.title)} description={t(Copyright.intro)} />
      <CopyrightNoticePage />
    </>
  );
}

CopyrightNoticeRoute.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
