import { ReactElement, useContext, useEffect, useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { Button } from 'antd';
import {
  ArrowUpRight01Icon,
  CheckmarkCircle02Icon,
  Download04Icon,
  SystemUpdate01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { getGithubRelease, isNewerVersion } from '../../utils/apis';
import { ServerStatusContext } from '../../utils/server-status-context';
import { readableBytes } from '../../utils/images';
import { Localization } from '../../types/localization';
import { DataColumn, DataTable } from '../../components/admin/data/DataTable';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Icon } from '../../components/ui/Icon/Icon';
import listStyles from '../../components/admin/data/pages.module.scss';
import { formatDateOnly } from '../../components/admin/data/formatWhen';
import styles from '../../components/admin/data/support.module.scss';

type Asset = {
  id: number;
  name: string;
  size: number;
  browser_download_url: string;
};

// Every field is missing when no release is published or it cannot be reached.
type Release = {
  html_url?: string;
  name?: string;
  tag_name?: string;
  created_at?: string;
  body?: string;
  assets?: Asset[];
};

const { Upgrade: U } = Localization.Admin;

const Upgrade = () => {
  const { t } = useTranslation();
  const { versionNumber } = useContext(ServerStatusContext) || {};
  const [release, setRelease] = useState<Release | null>(null);

  useEffect(() => {
    getGithubRelease().then(result => setRelease(result || {}));
  }, []);

  const version = release?.tag_name?.replace(/^v/, '');
  const isNewer = isNewerVersion(version, versionNumber);
  const running = versionNumber ? t(U.running, { version: versionNumber }) : '';

  const columns: DataColumn<Asset>[] = [
    {
      title: t(U.file),
      dataIndex: 'name',
      key: 'name',
      narrow: 'lead',
      render: (name, asset) => (
        <a className={styles.download} href={asset.browser_download_url}>
          <Icon icon={Download04Icon} size={16} />
          {name}
        </a>
      ),
    },
    {
      title: t(U.size),
      dataIndex: 'size',
      key: 'size',
      width: '8rem',
      narrow: 'actions',
      render: size => <span className={listStyles.meta}>{size ? readableBytes(size) : ''}</span>,
    },
  ];

  const body = () => {
    if (!release) {
      return (
        <Panel>
          <div className={styles.waiting} aria-busy="true" />
        </Panel>
      );
    }

    if (!version) {
      return (
        <Panel>
          <EmptyState icon={<Icon icon={SystemUpdate01Icon} size={20} />} title={t(U.noRelease)}>
            {running} {t(U.noReleaseHint)}
          </EmptyState>
        </Panel>
      );
    }

    return (
      <>
        <Panel>
          <div className={styles.release}>
            <span className={styles.badge} data-tone={isNewer ? undefined : 'ok'}>
              <Icon icon={isNewer ? SystemUpdate01Icon : CheckmarkCircle02Icon} size={22} />
            </span>
            <div className={styles.releaseText}>
              <h2>{isNewer ? t(U.available, { version }) : t(U.upToDate)}</h2>
              <p>
                {running}{' '}
                {release.created_at &&
                  t(U.released, {
                    version,
                    date: formatDateOnly(release.created_at),
                  })}
              </p>
            </div>
            <Button
              type={isNewer ? 'primary' : 'default'}
              href={release.html_url}
              target="_blank"
              rel="noopener noreferrer"
              icon={<Icon icon={ArrowUpRight01Icon} size={16} mirrors />}
            >
              {t(U.viewRelease)}
            </Button>
          </div>
        </Panel>
        {release.body && (
          <Panel title={release.name || t(U.whatsNew)}>
            <div className={styles.notes}>
              <ReactMarkdown>{release.body}</ReactMarkdown>
            </div>
          </Panel>
        )}
        {release.assets?.length > 0 && (
          <Panel flush title={t(U.downloads)} description={t(U.downloadsHint)}>
            <DataTable columns={columns} dataSource={release.assets} rowKey="id" />
          </Panel>
        )}
      </>
    );
  };

  return (
    <div className="upgrade-page">
      <PageHeader title={t(U.title)} description={t(U.description)} />
      {body()}
    </div>
  );
};

Upgrade.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default Upgrade;
