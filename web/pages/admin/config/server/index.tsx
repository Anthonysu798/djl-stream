import { ReactElement, useContext, useEffect, useState } from 'react';
import { useRouter } from 'next/router';
import { useTranslation } from '../../../../utils/i18n';

import StreamKeys from '../../../../components/admin/config/server/StreamKeys';
import ServerConfig from '../../../../components/admin/config/server/ServerConfig';
import StorageConfig from '../../../../components/admin/config/server/StorageConfig';
import { PageHeader } from '../../../../components/admin/ui/AdminPage';
import { AdminTabs } from '../../../../components/admin/ui/AdminTabs';
import { AdminLayout } from '../../../../components/layouts/AdminLayout';
import { Localization } from '../../../../types/localization';
import { ServerStatusContext } from '../../../../utils/server-status-context';

export default function ServerSettings() {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};
  const { streamKeyOverridden } = serverConfig;
  const { query } = useRouter();
  const [tab, setTab] = useState('1');

  // Links from elsewhere can open a tab, as in ?tab=2.
  useEffect(() => {
    if (['1', '2', '3'].includes(query.tab as string)) setTab(query.tab as string);
  }, [query.tab]);

  return (
    <div className="config-public-details-page">
      <PageHeader
        title={t(Localization.Admin.Server.title)}
        description={t(Localization.Admin.Server.description)}
      />
      <AdminTabs
        activeKey={tab === '2' && streamKeyOverridden ? '1' : tab}
        onChange={setTab}
        items={[
          {
            label: t(Localization.Admin.Server.tabServer),
            key: '1',
            children: <ServerConfig />,
          },
          !streamKeyOverridden && {
            label: t(Localization.Admin.Server.tabKeys),
            key: '2',
            children: <StreamKeys />,
          },
          {
            label: t(Localization.Admin.Server.tabStorage),
            key: '3',
            children: <StorageConfig />,
          },
        ].filter(Boolean)}
      />
    </div>
  );
}

ServerSettings.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
