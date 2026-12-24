import { Input } from 'antd';
import { FilterDropdownProps, SortOrder } from 'antd/lib/table/interface';
import { formatDistanceToNow } from 'date-fns';
import { FC } from 'react';
import cn from 'classnames';
import { useTranslation } from 'next-export-i18n';
import { Search01Icon, UserMultiple02Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../types/localization';
import { Client } from '../../types/chat';
import { UserPopover } from './UserPopover';
import { BanUserButton } from './BanUserButton';
import { UserPills } from './data/UserPills';
import { formatUAstring } from '../../utils/format';
import { Icon } from '../ui/Icon/Icon';
import { EmptyState } from './ui/AdminPage';
import { DataColumn, DataTable } from './data/DataTable';
import styles from './ClientTable.module.scss';

export type ClientTableProps = {
  data: Client[];
  // Called after someone was banned or given another role.
  onChanged?: () => void;
};

export const ClientTable: FC<ClientTableProps> = ({ data, onChanged }) => {
  const { t } = useTranslation();
  const { Clients } = Localization.Admin;
  const columns: DataColumn<Client>[] = [
    {
      title: t(Clients.name),
      key: 'username',
      narrow: 'lead',
      // eslint-disable-next-line react/destructuring-assignment
      render: (client: Client) => {
        const { user, connectedAt, messageCount, userAgent } = client;
        const connectionInfo = { connectedAt, messageCount, userAgent };
        return (
          <div className={styles.who}>
            <UserPopover user={user} connectionInfo={connectionInfo} onChanged={onChanged}>
              <span className="display-name">{user.displayName}</span>
            </UserPopover>
            <UserPills user={user} />
          </div>
        );
      },
      sorter: (a: any, b: any) => a.user.displayName.localeCompare(b.user.displayName),
      filterIcon: <Icon icon={Search01Icon} size={14} />,
      // eslint-disable-next-line react/no-unstable-nested-components
      filterDropdown: ({ setSelectedKeys, selectedKeys, confirm }: FilterDropdownProps) => (
        <div className={styles.filter}>
          <Input
            autoFocus
            allowClear
            placeholder={t(Clients.searchName)}
            aria-label={t(Clients.searchName)}
            value={`${selectedKeys[0] ?? ''}`}
            onChange={e => {
              setSelectedKeys(e.target.value ? [e.target.value] : []);
              confirm({ closeDropdown: false });
            }}
            onPressEnter={() => confirm()}
          />
        </div>
      ),
      onFilter: (value: string, record: Client) =>
        record.user.displayName.toLowerCase().includes(value.toLowerCase()),
      sortDirections: ['ascend', 'descend'] as SortOrder[],
    },
    {
      title: t(Clients.messagesSent),
      dataIndex: 'messageCount',
      key: 'messageCount',
      className: 'number-col',
      align: 'right',
      sorter: (a: any, b: any) => a.messageCount - b.messageCount,
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: t(Clients.connected),
      dataIndex: 'connectedAt',
      key: 'connectedAt',
      defaultSortOrder: 'ascend',
      render: (time: Date) => formatDistanceToNow(new Date(time)),
      sorter: (a: any, b: any) =>
        new Date(b.connectedAt).getTime() - new Date(a.connectedAt).getTime(),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: t(Clients.browser),
      dataIndex: 'userAgent',
      key: 'userAgent',
      width: '12rem',
      render: (ua: string) => formatUAstring(ua),
    },
    {
      title: t(Clients.location),
      dataIndex: 'geo',
      key: 'geo',
      render: geo => (geo ? `${geo.regionName}, ${geo.countryCode}` : '-'),
    },
    {
      title: <span className={styles.srOnly}>{t(Clients.actions)}</span>,
      key: 'block',
      narrow: 'actions',
      className: 'actions-col',
      render: (_, row) => (
        <BanUserButton user={row.user} isEnabled={!row.user.disabledAt} onClick={onChanged} />
      ),
    },
  ];

  if (!data?.length) {
    return (
      <EmptyState icon={<Icon icon={UserMultiple02Icon} size={20} />} title={t(Clients.empty)}>
        {t(Clients.emptyHint)}
      </EmptyState>
    );
  }

  return (
    <DataTable
      className={cn('table-container', styles.table)}
      pagination={{ hideOnSinglePage: true }}
      columns={columns}
      dataSource={data}
      rowKey="id"
    />
  );
};
