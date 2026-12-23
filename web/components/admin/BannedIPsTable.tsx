import { FC } from 'react';
import { Globe02Icon, UndoIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { BANNED_IP_REMOVE, fetchData } from '../../utils/apis';
import { Localization } from '../../types/localization';
import { useToastStack } from '../arc/toast-stack/toast-stack';
import { Icon } from '../ui/Icon/Icon';
import { confirmAction } from './data/confirmAction';
import { DataColumn, DataTable } from './data/DataTable';
import { formatWhen } from './data/formatWhen';
import { RowAction, RowActions } from './data/RowActions';
import { EmptyState } from './ui/AdminPage';

export type BannedIP = {
  ipAddress: string;
  notes?: string;
  createdAt: string | Date;
};

export type UserTableProps = {
  data: BannedIP[];
  // Called after an address was allowed again.
  onChanged?: () => void;
};

const { Users, Data } = Localization.Admin;

export const BannedIPsTable: FC<UserTableProps> = ({ data, onChanged }) => {
  const { t } = useTranslation();
  const { toast } = useToastStack();

  const allow = (value: string) =>
    confirmAction({
      title: t(Users.allowIpTitle, { ip: value }),
      content: t(Users.allowIpBody),
      okText: t(Users.allowIp),
      cancelText: t(Data.cancel),
      onOk: async () => {
        try {
          await fetchData(BANNED_IP_REMOVE, { data: { value }, method: 'POST', auth: true });
          toast({ type: 'success', title: t(Users.allowIpDone, { ip: value }) });
          onChanged?.();
          return true;
        } catch (error) {
          toast({ type: 'error', title: t(Users.actionFailed), description: error?.message });
          return false;
        }
      },
    });

  const columns: DataColumn<BannedIP>[] = [
    { title: t(Users.ipAddress), dataIndex: 'ipAddress', key: 'ipAddress', narrow: 'lead' },
    { title: t(Users.ipReason), dataIndex: 'notes', key: 'notes' },
    {
      title: t(Users.bannedOn),
      dataIndex: 'createdAt',
      key: 'createdAt',
      width: '12rem',
      render: (date: string) => formatWhen(date),
      sorter: (a, b) => new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime(),
      sortDirections: ['descend', 'ascend'],
    },
    {
      key: 'actions',
      width: '4rem',
      narrow: 'actions',
      render: (_, ip) => (
        <RowActions>
          <RowAction icon={UndoIcon} label={t(Users.allowIp)} onClick={() => allow(ip.ipAddress)} />
        </RowActions>
      ),
    },
  ];

  return (
    <DataTable
      columns={columns}
      dataSource={data}
      rowKey="ipAddress"
      pagination={{ hideOnSinglePage: true }}
      empty={
        <EmptyState icon={<Icon icon={Globe02Icon} size={20} />} title={t(Users.noIpBans)}>
          {t(Users.noIpBansHint)}
        </EmptyState>
      }
    />
  );
};
