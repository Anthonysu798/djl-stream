import { ReactElement } from 'react';
import { HelpHome } from '../../components/platform/info/HelpHome';
import { PageHead } from '../../components/platform/info/PageHead';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';
import { Localization } from '../../types/localization';
import { useTranslation } from '../../utils/useTranslation';

const { Info, Shell } = Localization.Platform;

export default function HelpPage() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Shell.help)} description={t(Info.helpDescription)} />
      <HelpHome />
    </>
  );
}

HelpPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
