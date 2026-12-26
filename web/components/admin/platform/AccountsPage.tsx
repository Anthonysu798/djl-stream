import { FC, useEffect, useRef, useState } from 'react';
import {
  ArrowUpRight01Icon,
  Delete02Icon,
  UserBlock01Icon,
  UserCheck01Icon,
  UserGroupIcon,
} from '@hugeicons/core-free-icons';
import { AdminAccount } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { formatDateOnly } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import SegmentedControl from '../../arc/segmented-control/segmented-control';
import { Avatar } from '../../platform/Avatar/Avatar';
import { Icon } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { NoMatches } from '../data/NoMatches';
import { Pill } from '../data/Pill';
import { RowAction, RowActions } from '../data/RowActions';
import { SearchField, Toolbar } from '../data/Toolbar';
import { useDebounced } from '../data/useDebounced';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { DeleteAccountDialog } from './DeleteAccountDialog';
import { SuspendDialog } from './SuspendDialog';
import { noticeSignedOut, usePlatformRequest } from './usePlatformRequest';
import pages from '../data/pages.module.scss';
import styles from './platform.module.scss';

const { Operator, Shell } = Localization.Platform;
const { Nav, Users } = Localization.Admin;

const PAGE_SIZE = 25;

type State = 'all' | 'live' | 'suspended';

// Everybody who signed up, and what the operator can do about them.
export const AccountsPage: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const [accounts, setAccounts] = useState<AdminAccount[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [state, setState] = useState<State>('all');
  const [query, setQuery] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  const [failed, setFailed] = useState(false);
  const [suspending, setSuspending] = useState<AdminAccount | null>(null);
  const [deleting, setDeleting] = useState<AdminAccount | null>(null);
  const search = useDebounced(query.trim());

  // Reset while rendering, so a new search never asks for the old page first.
  const [searched, setSearched] = useState(search);
  if (search !== searched) {
    setSearched(search);
    setPage(1);
  }

  const latest = useRef(0);
  const load = async () => {
    latest.current += 1;
    const mine = latest.current;
    setIsLoading(true);
    try {
      const answer = await platformApi.getPlatformAccounts({
        q: search,
        state,
        offset: (page - 1) * PAGE_SIZE,
        limit: PAGE_SIZE,
      });
      if (mine !== latest.current) return;
      setFailed(false);
      setTotal(answer.total);
      // The last account of a page can leave it, and take the page with it.
      const lastPage = Math.max(1, Math.ceil(answer.total / PAGE_SIZE));
      if (page > lastPage) setPage(lastPage);
      else setAccounts(answer.accounts);
    } catch (error) {
      if (mine !== latest.current) return;
      noticeSignedOut(error);
      setFailed(true);
      setAccounts([]);
    }
    setIsLoading(false);
  };

  useEffect(() => {
    load();
  }, [page, search, state]);

  const clearFilters = () => {
    setQuery('');
    setState('all');
    setPage(1);
  };

  const restore = async ({ id, username }: AdminAccount) => {
    await run(() => platformApi.restoreAccount(id), t(Operator.restoreDone, { name: username }));
    load();
  };

  const suspend = async ({ id, username }: AdminAccount, reason: string) => {
    const worked = await run(
      () => platformApi.suspendAccount(id, { reason }),
      t(Operator.suspendDone, { name: username }),
    );
    if (worked) load();
    return worked;
  };

  const remove = async ({ id, username }: AdminAccount) => {
    const worked = await run(
      () => platformApi.deletePlatformAccount(id),
      t(Users.deleteDone, { name: username }),
    );
    if (worked) load();
    return worked;
  };

  const columns: DataColumn<AdminAccount>[] = [
    {
      title: t(Operator.account),
      key: 'account',
      narrow: 'lead',
      render: (_, { username, email, avatarUrl }) => {
        const at = email.lastIndexOf('@') + 1;
        return (
          <span className={styles.account}>
            <Avatar name={username} src={avatarUrl} size={32} />
            <span className={styles.stack}>
              <strong>{username}</strong>
              {/* Where it is narrow, it breaks after the @ rather than in a word. */}
              <span>
                {email.slice(0, at)}
                <wbr />
                {email.slice(at)}
              </span>
            </span>
          </span>
        );
      },
    },
    {
      title: t(Operator.state),
      key: 'state',
      width: '22%',
      narrow: 'block',
      render: (_, { isLive, suspendedAt, suspendedReason, emailVerified }) => (
        <span className={styles.stack}>
          <span className={styles.states}>
            {isLive && <span className={styles.live}>{t(Shell.live)}</span>}
            {suspendedAt && <Pill tone="error">{t(Operator.suspended)}</Pill>}
            {!emailVerified && <Pill tone="warning">{t(Operator.unverified)}</Pill>}
          </span>
          {suspendedAt && suspendedReason && <span>{suspendedReason}</span>}
        </span>
      ),
    },
    {
      title: t(Users.joined),
      key: 'joined',
      width: '8rem',
      render: (_, { createdAt }) => <span className={pages.meta}>{formatDateOnly(createdAt)}</span>,
    },
    {
      title: t(Operator.lastSeen),
      key: 'seen',
      width: '9.5rem',
      // On windows in between there is no room for all of it.
      responsive: ['xs', 'xl'],
      render: (_, { lastSeenAt }) =>
        lastSeenAt && <span className={pages.meta}>{formatWhen(lastSeenAt)}</span>,
    },
    {
      title: t(Nav.followers),
      key: 'followers',
      width: '7rem',
      align: 'end',
      render: (_, { followerCount }) => followerCount.toLocaleString(),
    },
    {
      key: 'actions',
      width: '8.5rem',
      narrow: 'actions',
      render: (_, account) => (
        <RowActions>
          <RowAction
            icon={ArrowUpRight01Icon}
            label={t(Operator.openChannel)}
            href={`/${encodeURIComponent(account.username)}/`}
            target="_blank"
          />
          {account.suspendedAt ? (
            <RowAction
              icon={UserCheck01Icon}
              label={t(Operator.restore)}
              onClick={() => restore(account)}
            />
          ) : (
            <RowAction
              danger
              icon={UserBlock01Icon}
              label={t(Operator.suspend)}
              onClick={() => setSuspending(account)}
            />
          )}
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(Operator.deleteForGood)}
            onClick={() => setDeleting(account)}
          />
        </RowActions>
      ),
    },
  ];

  return (
    <>
      <PageHeader title={t(Operator.accounts)} description={t(Operator.accountsHint)} />
      <Panel flush>
        <Toolbar
          end={
            <SegmentedControl
              label={t(Operator.state)}
              value={state}
              onValueChange={value => {
                setState(value as State);
                setPage(1);
              }}
              options={[
                { value: 'all', label: t(Users.filterAll) },
                { value: 'live', label: t(Shell.live) },
                { value: 'suspended', label: t(Operator.suspended) },
              ]}
            />
          }
        >
          <SearchField value={query} onChange={setQuery} label={t(Operator.searchAccounts)} />
        </Toolbar>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={accounts}
            loading={isLoading}
            rowKey="id"
            pagination={{
              current: page,
              pageSize: PAGE_SIZE,
              total,
              showSizeChanger: false,
              hideOnSinglePage: true,
              onChange: setPage,
            }}
            empty={
              search || state !== 'all' ? (
                <NoMatches onClear={clearFilters} />
              ) : (
                <EmptyState
                  icon={<Icon icon={UserGroupIcon} size={20} />}
                  title={t(Operator.noAccounts)}
                >
                  {t(Operator.noAccountsHint)}
                </EmptyState>
              )
            }
          />
        )}
      </Panel>
      {deleting && (
        <DeleteAccountDialog
          name={deleting.username}
          onClose={() => setDeleting(null)}
          onDelete={() => remove(deleting)}
        />
      )}
      {suspending && (
        <SuspendDialog
          name={suspending.username}
          onClose={() => setSuspending(null)}
          onSuspend={reason => suspend(suspending, reason)}
        />
      )}
    </>
  );
};
