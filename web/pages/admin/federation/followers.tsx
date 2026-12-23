import { ReactElement, useContext, useEffect, useState } from 'react';
import { Button } from 'antd';
import {
  UserAdd01Icon,
  UserBlock01Icon,
  UserLove01Icon,
  UserRemove01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { ServerStatusContext } from '../../../utils/server-status-context';
import {
  FOLLOWERS,
  FOLLOWERS_PENDING,
  SET_FOLLOWER_APPROVAL,
  FOLLOWERS_BLOCKED,
  REMOVE_FOLLOWER,
  fetchData,
} from '../../../utils/apis';
import { isEmptyObject } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import SegmentedControl from '../../../components/arc/segmented-control/segmented-control';
import { useToastStack } from '../../../components/arc/toast-stack/toast-stack';
import { confirmAction } from '../../../components/admin/data/confirmAction';
import { DataColumn, DataTable } from '../../../components/admin/data/DataTable';
import { formatWhen } from '../../../components/admin/data/formatWhen';
import { LoadFailed } from '../../../components/admin/data/LoadFailed';
import { Peer } from '../../../components/admin/data/Peer';
import { RowAction, RowActions } from '../../../components/admin/data/RowActions';
import { SafeLink } from '../../../components/admin/data/SafeLink';
import { Count } from '../../../components/admin/data/Toolbar';
import { EmptyState, PageHeader, Panel } from '../../../components/admin/ui/AdminPage';
import { LinkButton } from '../../../components/admin/ui/LinkButton';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { Icon } from '../../../components/ui/Icon/Icon';
import styles from '../../../components/admin/data/pages.module.scss';

export interface Follower {
  link: string;
  username: string;
  image: string;
  name: string;
  timestamp: Date;
  approved: Date;
}

type View = 'followers' | 'requests' | 'blocked';

const PAGE_SIZE = 25;

const { Followers: F, Data } = Localization.Admin;

const nameOf = (follower: Follower) => follower.name || follower.username || follower.link;

export default function FediverseFollowers() {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const [pending, setPending] = useState<Follower[]>([]);
  const [blocked, setBlocked] = useState<Follower[]>([]);
  const [followers, setFollowers] = useState<Follower[]>([]);
  const [totalCount, setTotalCount] = useState(0);
  const [currentPage, setCurrentPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [view, setView] = useState<View>('followers');

  const { serverConfig } = useContext(ServerStatusContext) || {};
  const { enabled, isPrivate } = serverConfig?.federation || {};

  const getFollowers = async () => {
    const offset = (currentPage - 1) * PAGE_SIZE;
    try {
      const [active, requests, rejected] = await Promise.all([
        fetchData(`${FOLLOWERS}?offset=${offset}&limit=${PAGE_SIZE}`, { auth: true }),
        fetchData(FOLLOWERS_PENDING, { auth: true }),
        fetchData(FOLLOWERS_BLOCKED, { auth: true }),
      ]);
      const total = active?.total || 0;
      // Removing the last person on a page leaves that page without rows.
      const lastPage = Math.max(1, Math.ceil(total / PAGE_SIZE));
      if (currentPage > lastPage) setCurrentPage(lastPage);
      else setFollowers(isEmptyObject(active?.results) ? [] : active.results);
      setTotalCount(total);
      setPending(isEmptyObject(requests) ? [] : requests);
      setBlocked(isEmptyObject(rejected) ? [] : rejected);
      setFailed(false);
    } catch (error) {
      setFailed(true);
      toast({ type: 'error', title: t(F.loadFailed), description: error?.message });
    }
    setLoading(false);
  };

  useEffect(() => {
    getFollowers();
  }, [currentPage]);

  // Every action changes which list someone is on, so all are fetched again.
  const run = async (url: string, data: Record<string, unknown>, done: string) => {
    try {
      await fetchData(url, { auth: true, method: 'POST', data });
      toast({ type: 'success', title: done });
      await getFollowers();
      return true;
    } catch (error) {
      toast({ type: 'error', title: t(F.actionFailed), description: error?.message });
      return false;
    }
  };

  const setApproval = (follower: Follower, approved: boolean) =>
    run(
      SET_FOLLOWER_APPROVAL,
      { actorIRI: follower.link, approved },
      t(approved ? F.approved : F.blockedDone, { name: nameOf(follower) }),
    );

  const block = (follower: Follower) =>
    confirmAction({
      title: t(F.blockTitle, { name: nameOf(follower) }),
      content: t(F.blockBody),
      okText: t(F.block),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: () => setApproval(follower, false),
    });

  // Removing leaves them free to follow again.
  const remove = (follower: Follower) =>
    confirmAction({
      title: t(F.removeTitle, { name: nameOf(follower) }),
      content: t(F.removeBody),
      okText: t(F.remove),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: () =>
        run(REMOVE_FOLLOWER, { actorIRI: follower.link }, t(F.removed, { name: nameOf(follower) })),
    });

  const person: DataColumn<Follower>[] = [
    {
      title: t(F.name),
      key: 'name',
      width: '34%',
      narrow: 'lead',
      render: (_, follower) => (
        <Peer
          name={nameOf(follower)}
          href={follower.link}
          image={follower.image}
          detail={follower.name ? follower.username : undefined}
        />
      ),
    },
    {
      title: t(F.address),
      dataIndex: 'link',
      key: 'link',
      narrow: 'block',
      render: link => (
        <span className={styles.meta}>
          <SafeLink href={link}>{link}</SafeLink>
        </span>
      ),
    },
  ];

  const when = (title: string): DataColumn<Follower> => ({
    title,
    dataIndex: 'timestamp',
    key: 'timestamp',
    width: '10rem',
    render: timestamp => <span className={styles.meta}>{formatWhen(timestamp)}</span>,
    sorter: (a, b) => new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime(),
    sortDirections: ['descend', 'ascend'],
    defaultSortOrder: 'descend',
  });

  const approveButton = (follower: Follower) => (
    <Button size="small" type="primary" onClick={() => setApproval(follower, true)}>
      {t(F.approve)}
    </Button>
  );

  const actions: Record<View, DataColumn<Follower>> = {
    followers: {
      key: 'actions',
      width: '7rem',
      narrow: 'actions',
      render: (_, follower) => (
        <RowActions>
          <RowAction
            icon={UserRemove01Icon}
            label={t(F.removeNamed, { name: nameOf(follower) })}
            onClick={() => remove(follower)}
          />
          <RowAction
            danger
            icon={UserBlock01Icon}
            label={t(F.blockNamed, { name: nameOf(follower) })}
            onClick={() => block(follower)}
          />
        </RowActions>
      ),
    },
    requests: {
      key: 'actions',
      width: '13rem',
      narrow: 'block',
      render: (_, follower) => (
        <RowActions pinned>
          <span className={styles.pair}>
            <Button size="small" onClick={() => block(follower)}>
              {t(F.reject)}
            </Button>
            {approveButton(follower)}
          </span>
        </RowActions>
      ),
    },
    blocked: {
      key: 'actions',
      width: '8rem',
      narrow: 'actions',
      render: (_, follower) => <RowActions pinned>{approveButton(follower)}</RowActions>,
    },
  };

  // Every list comes from the same load, so they fail together.
  const orFailed = (empty: ReactElement) =>
    failed ? <LoadFailed onRetry={getFollowers} /> : empty;

  const lists = {
    followers: (
      <DataTable
        columns={[...person, when(t(F.since)), actions.followers]}
        dataSource={followers}
        loading={loading}
        rowKey="link"
        pagination={{
          current: currentPage,
          pageSize: PAGE_SIZE,
          hideOnSinglePage: true,
          showSizeChanger: false,
          total: totalCount,
        }}
        onChange={pagination => setCurrentPage(pagination.current)}
        empty={
          enabled ? (
            orFailed(
              <EmptyState icon={<Icon icon={UserLove01Icon} size={20} />} title={t(F.empty)}>
                {t(F.emptyHint)}
              </EmptyState>,
            )
          ) : (
            <EmptyState
              icon={<Icon icon={UserLove01Icon} size={20} />}
              title={t(F.disabled)}
              action={
                <LinkButton type="primary" href="/admin/config-federation">
                  {t(F.openSettings)}
                </LinkButton>
              }
            >
              {t(F.disabledHint)}
            </EmptyState>
          )
        }
      />
    ),
    requests: (
      <DataTable
        columns={[...person, when(t(F.requested)), actions.requests]}
        dataSource={pending}
        rowKey="link"
        pagination={{ hideOnSinglePage: true }}
        empty={orFailed(
          <EmptyState icon={<Icon icon={UserAdd01Icon} size={20} />} title={t(F.noRequests)}>
            {t(F.noRequestsHint)}
          </EmptyState>,
        )}
      />
    ),
    blocked: (
      <DataTable
        columns={[...person, when(t(F.blockedOn)), actions.blocked]}
        dataSource={blocked}
        rowKey="link"
        pagination={{ hideOnSinglePage: true }}
        empty={orFailed(
          <EmptyState icon={<Icon icon={UserBlock01Icon} size={20} />} title={t(F.noBlocked)}>
            {t(F.noBlockedHint)}
          </EmptyState>,
        )}
      />
    ),
  };

  return (
    <div className="followers-section">
      <PageHeader title={t(F.title)} description={t(F.description)} />
      <div className={styles.views}>
        <SegmentedControl
          label={t(F.show)}
          value={view}
          onValueChange={value => setView(value as View)}
          options={[
            {
              value: 'followers',
              label: t(F.viewFollowers),
              accessory: <Count value={totalCount} />,
            },
            ...(isPrivate
              ? [
                  {
                    value: 'requests',
                    label: t(F.viewRequests),
                    accessory: <Count attention={pending.length > 0} value={pending.length} />,
                  },
                ]
              : []),
            {
              value: 'blocked',
              label: t(F.viewBlocked),
              accessory: <Count value={blocked.length} />,
            },
          ]}
        />
      </div>
      <Panel flush>{lists[view]}</Panel>
    </div>
  );
}

FediverseFollowers.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
