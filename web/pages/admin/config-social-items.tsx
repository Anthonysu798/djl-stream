import { ReactElement } from 'react';
import { useTranslation } from '../../utils/i18n';
import EditSocialLinks from '../../components/admin/config/general/EditSocialLinks';
import { PageHeader } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Localization } from '../../types/localization';

export default function ConfigSocialThings() {
  const { t } = useTranslation();
  return (
    <>
      <PageHeader
        title={t(Localization.Admin.SocialItems.title)}
        description={t(Localization.Admin.SocialItems.description)}
      />
      <EditSocialLinks />
    </>
  );
}

ConfigSocialThings.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
