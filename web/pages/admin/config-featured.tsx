import { Button } from 'antd';
import { useTranslation } from '../../utils/i18n';
import { ReactElement, useContext, useState } from 'react';
import { Add01Icon, StarIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../types/localization';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import SegmentedControl from '../../components/arc/segmented-control/segmented-control';
import { Count } from '../../components/admin/data/Toolbar';
import { DirectoryListings } from '../../components/admin/FederatedServers/DirectoryListings';
import { FeatureRequests } from '../../components/admin/FederatedServers/FeatureRequests';
import { FeatureStreamModal } from '../../components/admin/FederatedServers/FeatureStreamModal';
import { FederatedServersTable } from '../../components/admin/FederatedServers/FederatedServersTable';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { LinkButton } from '../../components/admin/ui/LinkButton';
import { Icon } from '../../components/ui/Icon/Icon';
import { useFederatedServers } from '../../hooks/useFederatedServers';
import { useFeatureRequests } from '../../hooks/useFeatureRequests';
import { useDirectoryFollowers } from '../../hooks/useDirectoryFollowers';
import { ServerStatusContext } from '../../utils/server-status-context';
import styles from '../../components/admin/data/pages.module.scss';

const { FeaturedStreams: F } = Localization.Admin;

const ConfigFeatured = () => {
  const { t } = useTranslation();
  const [modalOpen, setModalOpen] = useState(false);
  const [view, setView] = useState('featuring');
  const { serverConfig } = useContext(ServerStatusContext) || {};
  const federationEnabled = serverConfig?.federation?.enabled;

  const {
    servers,
    loading: serversLoading,
    addServer,
    removeServer,
    reorderServer,
  } = useFederatedServers(true);
  const { requests, approve, reject } = useFeatureRequests();
  const {
    directories,
    loading: directoriesLoading,
    remove: removeDirectory,
    resendApproval,
  } = useDirectoryFollowers();

  const header = (
    <PageHeader
      title={t(F.pageTitle)}
      description={t(F.pageDescription)}
      actions={
        federationEnabled && (
          <Button
            type="primary"
            icon={<Icon icon={Add01Icon} size={16} />}
            onClick={() => setModalOpen(true)}
          >
            {t(F.featureStreamButton)}
          </Button>
        )
      }
    />
  );

  if (!federationEnabled) {
    return (
      <>
        {header}
        <Panel>
          <EmptyState
            icon={<Icon icon={StarIcon} size={20} />}
            title={t(F.socialFeaturesRequired)}
            action={
              <LinkButton type="primary" href="/admin/config-federation">
                {t(F.federationSettings)}
              </LinkButton>
            }
          >
            {t(F.socialFeaturesHint)}
          </EmptyState>
        </Panel>
      </>
    );
  }

  return (
    <>
      {header}
      <div className={styles.views}>
        <SegmentedControl
          label={t(F.pageTitle)}
          value={view}
          onValueChange={setView}
          options={[
            {
              value: 'featuring',
              label: t(F.streamsYouFeatureTab),
              accessory: <Count value={servers.length} />,
            },
            {
              value: 'featuring-you',
              label: t(F.featuringYouTab),
              // Requests waiting for an answer outrank the size of the list.
              accessory:
                requests.length > 0 ? (
                  <Count attention value={requests.length} />
                ) : (
                  <Count value={directories.length} />
                ),
            },
          ]}
        />
      </div>

      {view === 'featuring' ? (
        <Panel flush>
          <FederatedServersTable
            servers={servers}
            loading={serversLoading}
            onRemove={removeServer}
            onReorder={reorderServer}
          />
        </Panel>
      ) : (
        <>
          <FeatureRequests requests={requests} onApprove={approve} onReject={reject} />
          <DirectoryListings
            directories={directories}
            loading={directoriesLoading}
            onRemove={removeDirectory}
            onResendApproval={resendApproval}
          />
        </>
      )}

      <FeatureStreamModal
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={async url => {
          await addServer(url);
          setView('featuring');
        }}
      />
    </>
  );
};

ConfigFeatured.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default ConfigFeatured;
