import { ReactElement } from 'react';
import { useTranslation } from '../../../../utils/i18n';

import GeneralConfig from '../../../../components/admin/config/general/GeneralConfig';
import AppearanceConfig from '../../../../components/admin/config/general/AppearanceConfig';
import { EditCustomJavascript } from '../../../../components/admin/EditCustomJavascript';
import { PageHeader } from '../../../../components/admin/ui/AdminPage';
import { AdminTabs } from '../../../../components/admin/ui/AdminTabs';
import { AdminLayout } from '../../../../components/layouts/AdminLayout';
import { Translation } from '../../../../components/ui/Translation/Translation';
import { Localization } from '../../../../types/localization';

export default function PublicFacingDetails() {
  const { t } = useTranslation();

  return (
    <div className="config-public-details-page">
      <PageHeader
        title={t(Localization.Admin.General.title)}
        description={
          <Translation
            translationKey={Localization.Admin.General.description}
            defaultText="What people see on your page."
          />
        }
      />
      <AdminTabs
        defaultActiveKey="1"
        items={[
          {
            label: t(Localization.Admin.General.tabGeneral),
            key: '1',
            children: <GeneralConfig />,
          },
          {
            label: t(Localization.Admin.General.tabAppearance),
            key: '2',
            children: <AppearanceConfig />,
          },
          {
            label: t(Localization.Admin.General.tabScripting),
            key: '3',
            children: <EditCustomJavascript />,
          },
        ]}
      />
    </div>
  );
}

PublicFacingDetails.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
