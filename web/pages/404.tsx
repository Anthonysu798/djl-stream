import { ReactElement } from 'react';
import { Button } from '../components/platform/Button/Button';
import { Notice } from '../components/platform/discover/Notice/Notice';
import { PageHead } from '../components/platform/info/PageHead';
import { PlatformLayout } from '../components/platform/Shell/PlatformLayout';
import { Localization } from '../types/localization';
import { useTranslation } from '../utils/useTranslation';

const { Errors, Shell } = Localization.Platform;

// The server answers with it for an address that has no page.
export default function NotFound() {
  const { t } = useTranslation();
  return (
    <>
      <PageHead title={t(Errors.not_found)} isPrivate />
      <Notice
        as="h1"
        title={t(Errors.not_found)}
        actions={
          <>
            <Button variant="primary" href="/">
              {t(Shell.home)}
            </Button>
            <Button href="/help">{t(Shell.help)}</Button>
          </>
        }
      />
    </>
  );
}

NotFound.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
