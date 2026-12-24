import { ReactElement } from 'react';
import { useTranslation } from 'next-export-i18n';
import { CodecSelector } from '../../components/admin/CodecSelector';
import { VideoLatency } from '../../components/admin/VideoLatency';
import { CurrentVariantsTable } from '../../components/admin/CurrentVariantsTable';
import { ReconnectWait } from '../../components/admin/ReconnectWait';
import { AutoplaySelector } from '../../components/admin/AutoplaySelector';
import { PageHeader } from '../../components/admin/ui/AdminPage';
import { Disclosure } from '../../components/admin/ui/Disclosure';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Translation } from '../../components/ui/Translation/Translation';
import { Localization } from '../../types/localization';

const { Video: Text } = Localization.Admin;

export default function ConfigVideoSettings() {
  const { t } = useTranslation();
  return (
    <>
      <PageHeader
        title={t(Text.title)}
        description={
          <Translation
            translationKey={Text.description}
            defaultText="The qualities your stream is offered in, and how it plays."
          />
        }
      />
      <CurrentVariantsTable />
      <VideoLatency />
      <ReconnectWait />
      <AutoplaySelector />
      <Disclosure title={t(Text.advanced)} description={t(Text.advancedDescription)}>
        <CodecSelector />
      </Disclosure>
    </>
  );
}

ConfigVideoSettings.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
