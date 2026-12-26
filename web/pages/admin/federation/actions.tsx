import { ReactElement, useEffect, useState } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { FavouriteIcon, RepeatIcon, UserAdd01Icon } from '@hugeicons/core-free-icons';
import { FEDERATION_ACTIONS, fetchData } from '../../../utils/apis';
import { isEmptyObject } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import { useToastStack } from '../../../components/arc/toast-stack/toast-stack';
import { DataColumn, DataTable } from '../../../components/admin/data/DataTable';
import { formatWhen } from '../../../components/admin/data/formatWhen';
import { LoadFailed } from '../../../components/admin/data/LoadFailed';
import { Pill } from '../../../components/admin/data/Pill';
import { SafeLink } from '../../../components/admin/data/SafeLink';
import { EmptyState, PageHeader, Panel } from '../../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { Icon } from '../../../components/ui/Icon/Icon';
import styles from '../../../components/admin/data/pages.module.scss';

export interface Action {
  iri: string;
  actorIRI: string;
  type: string;
  timestamp: Date;
}

const PAGE_SIZE = 50;

const { FediverseActions: F } = Localization.Admin;

const kinds = {
  FEDIVERSE_ENGAGEMENT_REPOST: { icon: RepeatIcon, label: F.share },
  FEDIVERSE_ENGAGEMENT_LIKE: { icon: FavouriteIcon, label: F.like },
  FEDIVERSE_ENGAGEMENT_FOLLOW: { icon: UserAdd01Icon, label: F.follow },
};

export default function FediverseActions() {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [actions, setActions] = useState<Action[]>([]);
  const [totalCount, setTotalCount] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);

  const getActions = async () => {
    setLoading(true);
    try {
      const offset = (currentPage - 1) * PAGE_SIZE;
      const result = await fetchData(`${FEDERATION_ACTIONS}?offset=${offset}&limit=${PAGE_SIZE}`, {
        auth: true,
      });
      setTotalCount(result.total || 0);
      setActions(isEmptyObject(result.results) ? [] : result.results);
      setFailed(false);
    } catch (error) {
      setFailed(true);
      toast({ type: 'error', title: t(F.loadFailed), description: error?.message });
    }
    setLoading(false);
  };

  useEffect(() => {
    getActions();
  }, [currentPage]);

  const columns: DataColumn<Action>[] = [
    {
      title: t(F.what),
      dataIndex: 'type',
      key: 'type',
      width: '9rem',
      narrow: 'lead',
      render: (type: string) => {
        const kind = kinds[type];
        return <Pill icon={kind?.icon}>{kind ? t(kind.label) : type}</Pill>;
      },
    },
    {
      title: t(F.from),
      dataIndex: 'actorIRI',
      key: 'from',
      narrow: 'block',
      render: actorIRI => <SafeLink href={actorIRI}>{actorIRI}</SafeLink>,
    },
    {
      title: t(F.when),
      dataIndex: 'timestamp',
      key: 'timestamp',
      width: '11rem',
      narrow: 'actions',
      render: timestamp => <span className={styles.meta}>{formatWhen(timestamp)}</span>,
    },
  ];

  return (
    <>
      <PageHeader title={t(F.title)} description={t(F.description)} />
      <Panel flush>
        <DataTable
          columns={columns}
          dataSource={actions}
          loading={loading}
          rowKey={({ iri, type, actorIRI }) => `${iri}-${type}-${actorIRI}`}
          pagination={{
            current: currentPage,
            pageSize: PAGE_SIZE,
            hideOnSinglePage: true,
            showSizeChanger: false,
            total: totalCount,
          }}
          onChange={pagination => setCurrentPage(pagination.current)}
          empty={
            failed ? (
              <LoadFailed onRetry={getActions} />
            ) : (
              <EmptyState icon={<Icon icon={FavouriteIcon} size={20} />} title={t(F.empty)}>
                {t(F.emptyHint)}
              </EmptyState>
            )
          }
        />
      </Panel>
    </>
  );
}

FediverseActions.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
