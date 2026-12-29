import { ReactElement, useContext, useEffect, useRef, useState } from 'react';
import { SortOrder } from 'antd/lib/table/interface';
import { useTranslation } from '../../utils/i18n';
import {
  Shield01Icon,
  UserBlock01Icon,
  UserGroupIcon,
  Wifi01Icon,
} from '@hugeicons/core-free-icons';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { ServerStatusContext } from '../../utils/server-status-context';
import {
  USERS,
  MODERATORS,
  DISABLED_USERS,
  CONNECTED_CLIENTS,
  BANNED_IPS,
  fetchData,
} from '../../utils/apis';
import { User, Client } from '../../types/chat';
import { formatDateOnly } from '../../components/admin/data/formatWhen';
import SegmentedControl from '../../components/arc/segmented-control/segmented-control';
import { ClientTable } from '../../components/admin/ClientTable';
import { BannedIP, BannedIPsTable } from '../../components/admin/BannedIPsTable';
import { UserActionsDropdown } from '../../components/admin/UserActionsDropdown';
import { UserPopover } from '../../components/admin/UserPopover';
import { DataColumn, DataTable } from '../../components/admin/data/DataTable';
import { LoadFailed } from '../../components/admin/data/LoadFailed';
import { NoMatches } from '../../components/admin/data/NoMatches';
import { Count, SearchField, Toolbar } from '../../components/admin/data/Toolbar';
import { useDebounced } from '../../components/admin/data/useDebounced';
import { UserPills } from '../../components/admin/data/UserPills';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { Icon } from '../../components/ui/Icon/Icon';
import { Localization } from '../../types/localization';
import styles from '../../components/admin/data/pages.module.scss';

const PAGE_SIZE = 25;
const LIVE_FETCH_INTERVAL = 10 * 1000; // 10 sec

const { Users: U } = Localization.Admin;

type View = 'connected' | 'all' | 'moderators' | 'banned' | 'ipbans';

export default function UsersAdmin() {
  const context = useContext(ServerStatusContext);
  const { online } = context || {};
  const { t } = useTranslation();

  // "Everyone" is paginated, searched and sorted by the server.
  const [users, setUsers] = useState<User[]>([]);
  const [total, setTotal] = useState(0);
  const [everyone, setEveryone] = useState<number>();
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState('all');
  const [sort, setSort] = useState<'asc' | 'desc'>('desc');
  const [loading, setLoading] = useState(true);

  // Complete lists: the paginated endpoint cannot return a full set.
  const [moderators, setModerators] = useState<User[]>([]);
  const [bannedUsers, setBannedUsers] = useState<User[]>([]);

  const [clients, setClients] = useState<Client[]>([]);
  const [ipBans, setIPBans] = useState<BannedIP[]>([]);

  // Which of the lists above could not be read the last time.
  const [failed, setFailed] = useState<Partial<Record<View, boolean>>>({});
  const loaded = (list: View) => setFailed(current => ({ ...current, [list]: false }));
  const notLoaded = (list: View) => (error: unknown) => {
    // eslint-disable-next-line no-console
    console.error(`error fetching users (${list})`, error);
    setFailed(current => ({ ...current, [list]: true }));
  };

  const [query, setQuery] = useState('');
  const search = useDebounced(query.trim());

  // Reset while rendering, so a new search never asks for the old page first.
  const [searched, setSearched] = useState(search);
  if (search !== searched) {
    setSearched(search);
    setPage(1);
  }

  // Until the admin picks one, the view follows the stream: who is here while
  // live, everyone otherwise.
  const [picked, setPicked] = useState<View | null>(null);
  const view: View = picked ?? (online ? 'connected' : 'all');

  const latest = useRef(0);
  const getUsers = async () => {
    latest.current += 1;
    const request = latest.current;
    setLoading(true);
    try {
      const params = new URLSearchParams({
        offset: String((page - 1) * PAGE_SIZE),
        limit: String(PAGE_SIZE),
        sort,
      });
      if (search) params.set('search', search);
      if (status !== 'all') params.set('status', status);

      const result = await fetchData(`${USERS}?${params.toString()}`, { auth: true });
      if (request !== latest.current) return;
      const matches = result?.total || 0;
      // A user can leave the list they were on, and take the last page with them.
      const lastPage = Math.max(1, Math.ceil(matches / PAGE_SIZE));
      if (page > lastPage) setPage(lastPage);
      else setUsers(result?.results || []);
      setTotal(matches);
      loaded('all');
      if (!search && status === 'all') setEveryone(matches);
    } catch (error) {
      if (request !== latest.current) return;
      notLoaded('all')(error);
      setUsers([]);
      setTotal(0);
    } finally {
      if (request === latest.current) setLoading(false);
    }
  };

  const getLists = () =>
    Promise.all([
      fetchData(MODERATORS, { auth: true })
        .then(result => {
          setModerators(result || []);
          loaded('moderators');
        })
        .catch(notLoaded('moderators')),
      fetchData(DISABLED_USERS, { auth: true })
        .then(result => {
          setBannedUsers(result || []);
          loaded('banned');
        })
        .catch(notLoaded('banned')),
    ]);

  const getLiveInfo = () =>
    Promise.all([
      fetchData(CONNECTED_CLIENTS)
        .then((result: Client[]) => {
          // The API sends no id for a connection, and the table needs one.
          setClients(
            (result || []).map(client => ({
              ...client,
              id: `${client.user.id}-${client.connectedAt}`,
            })),
          );
          loaded('connected');
        })
        .catch(notLoaded('connected')),
      fetchData(BANNED_IPS)
        .then(result => {
          setIPBans(result || []);
          loaded('ipbans');
        })
        .catch(notLoaded('ipbans')),
    ]);

  // One action can move a user between every list on this page.
  const refresh = () => {
    getUsers();
    getLists();
    getLiveInfo();
  };

  useEffect(() => {
    getUsers();
  }, [page, search, status, sort]);

  useEffect(() => {
    getLists();
  }, []);

  useEffect(() => {
    getLiveInfo();
    const id = setInterval(getLiveInfo, LIVE_FETCH_INTERVAL);
    return () => clearInterval(id);
  }, [online]);

  const clearFilters = () => {
    setQuery('');
    setStatus('all');
    setPage(1);
  };

  const columns: DataColumn<User>[] = [
    {
      title: t(U.name),
      key: 'displayName',
      narrow: 'lead',
      render: (_, user) => (
        <UserPopover user={user} onChanged={refresh}>
          {user.displayName}
        </UserPopover>
      ),
    },
    {
      title: t(U.role),
      key: 'status',
      width: '30%',
      narrow: 'block',
      render: (_, user) => <UserPills user={user} showAuth />,
    },
    {
      title: t(U.joined),
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: '10rem',
      render: (date: Date) => <span className={styles.meta}>{formatDateOnly(date)}</span>,
      sorter: (a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime(),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, user) => <UserActionsDropdown user={user} onChanged={refresh} />,
    },
  ];

  const byName = (user: User) => user.displayName.toLowerCase().includes(search.toLowerCase());

  const userList = (data: User[], empty: ReactElement) => (
    <DataTable
      columns={columns}
      dataSource={data.filter(byName)}
      rowKey="id"
      pagination={{ pageSize: PAGE_SIZE, showSizeChanger: false, hideOnSinglePage: true }}
      empty={data.length > 0 ? <NoMatches onClear={clearFilters} /> : empty}
    />
  );

  const matchingClients = clients.filter(client => byName(client.user));

  const views: Record<View, () => ReactElement> = {
    connected: () => {
      if (!online) {
        return (
          <EmptyState icon={<Icon icon={Wifi01Icon} size={20} />} title={t(U.offlineTitle)}>
            {t(U.offlineHint)}
          </EmptyState>
        );
      }
      if (clients.length > 0 && matchingClients.length === 0) {
        return <NoMatches onClear={clearFilters} />;
      }
      return (
        <>
          <ClientTable data={matchingClients} onChanged={refresh} />
          <p className={styles.note}>
            {t(U.locationHint)}{' '}
            <a
              href="https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#viewers"
              target="_blank"
              rel="noopener noreferrer"
            >
              {t(U.locationLink)}
            </a>
          </p>
        </>
      );
    },
    all: () => (
      <DataTable
        // The server sorts across every page, so the column only reports it.
        columns={columns.map(column =>
          column.key === 'createdAt'
            ? {
                ...column,
                sorter: true,
                sortOrder: sort === 'asc' ? 'ascend' : 'descend',
                // Without the third step a click on "ascend" clears the sort
                // instead of turning it around.
                sortDirections: ['descend', 'ascend', 'descend'],
              }
            : column,
        )}
        dataSource={users}
        loading={loading}
        rowKey="id"
        pagination={{
          current: page,
          pageSize: PAGE_SIZE,
          total,
          showSizeChanger: false,
          hideOnSinglePage: true,
        }}
        onChange={(pagination, _filters, sorter) => {
          const active = Array.isArray(sorter) ? sorter[0] : sorter;
          const nextSort = active?.order === 'ascend' ? 'asc' : 'desc';
          if (active?.columnKey === 'createdAt' && nextSort !== sort) {
            setSort(nextSort);
            setPage(1);
            return;
          }
          setPage(pagination.current || 1);
        }}
        empty={
          search || status !== 'all' ? (
            <NoMatches onClear={clearFilters} />
          ) : (
            <EmptyState icon={<Icon icon={UserGroupIcon} size={20} />} title={t(U.noUsers)}>
              {t(U.noUsersHint)}
            </EmptyState>
          )
        }
      />
    ),
    moderators: () =>
      userList(
        moderators,
        <EmptyState icon={<Icon icon={Shield01Icon} size={20} />} title={t(U.noModerators)}>
          {t(U.noModeratorsHint)}
        </EmptyState>,
      ),
    banned: () =>
      userList(
        bannedUsers,
        <EmptyState icon={<Icon icon={UserBlock01Icon} size={20} />} title={t(U.noBanned)}>
          {t(U.noBannedHint)}
        </EmptyState>,
      ),
    ipbans: () => (
      <BannedIPsTable
        data={ipBans.filter(ip => ip.ipAddress.includes(search))}
        onChanged={refresh}
      />
    ),
  };

  // A list with rows keeps them; the next refresh may well succeed.
  const rowsIn: Record<View, number> = {
    connected: online ? clients.length : 1,
    all: users.length,
    moderators: moderators.length,
    banned: bannedUsers.length,
    ipbans: ipBans.length,
  };
  const unreadable = failed[view] && !rowsIn[view];

  const searchable = {
    connected: clients.length > 5,
    all: true,
    moderators: moderators.length > 5,
    banned: bannedUsers.length > 5,
    ipbans: ipBans.length > 5,
  }[view];

  return (
    <>
      <PageHeader title={t(U.pageTitle)} description={t(U.pageDescription)} />

      <div className={styles.views}>
        <SegmentedControl
          label={t(U.show)}
          value={view}
          onValueChange={next => {
            setPicked(next as View);
            clearFilters();
          }}
          options={[
            {
              value: 'connected',
              label: t(U.viewConnected),
              accessory: <Count value={online ? clients.length : 0} />,
            },
            {
              value: 'all',
              label: t(U.viewAll),
              accessory: everyone !== undefined && <Count value={everyone} />,
            },
            {
              value: 'moderators',
              label: t(U.viewModerators),
              accessory: <Count value={moderators.length} />,
            },
            {
              value: 'banned',
              label: t(U.viewBanned),
              accessory: <Count value={bannedUsers.length} />,
            },
            {
              value: 'ipbans',
              label: t(U.viewIpBans),
              accessory: <Count value={ipBans.length} />,
            },
          ]}
        />
      </div>

      <Panel flush>
        {(searchable || query) && (
          <Toolbar
            end={
              view === 'all' && (
                <SegmentedControl
                  label={t(U.filter)}
                  value={status}
                  onValueChange={value => {
                    setStatus(value);
                    setPage(1);
                  }}
                  options={[
                    { value: 'all', label: t(U.filterAll) },
                    { value: 'active', label: t(U.filterActive) },
                    { value: 'bots', label: t(U.filterBots) },
                  ]}
                />
              )
            }
          >
            <SearchField
              value={query}
              onChange={setQuery}
              label={t(view === 'ipbans' ? U.searchIp : U.searchPlaceholder)}
            />
          </Toolbar>
        )}
        {unreadable ? <LoadFailed onRetry={refresh} /> : views[view]()}
      </Panel>
    </>
  );
}

UsersAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
