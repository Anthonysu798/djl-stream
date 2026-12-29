import { FC, useState } from 'react';
import {
  Archive02Icon,
  Calendar03Icon,
  Delete02Icon,
  Download04Icon,
} from '@hugeicons/core-free-icons';
import { AccountRecord } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatDateOnly, formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { RowAction, RowActions } from '../data/RowActions';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { KeepLongerDialog } from './KeepLongerDialog';
import { usePages } from './usePages';
import { usePlatformRequest } from './usePlatformRequest';
import pages from '../data/pages.module.scss';
import styles from './platform.module.scss';

const { Operator, Safety } = Localization.Platform;
const { Data } = Localization.Admin;

const PAGE_SIZE = 25;

// What was known about accounts, for the police, a court or a claimant.
export const RecordsPage: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const [extending, setExtending] = useState<AccountRecord | null>(null);
  const { rows, isLoading, failed, load, pagination } = usePages<AccountRecord>(async query => {
    const { total, records } = await platformApi.getAccountRecords(query);
    return { total, rows: records };
  }, PAGE_SIZE);

  const extend = async ({ id, username }: AccountRecord, until: Date) => {
    const worked = await run(
      () => platformApi.extendAccountRecord(id, { keepUntil: until.toISOString() }),
      t(Safety.keepLongerDone, { name: username, date: formatDateOnly(until) }),
    );
    if (worked) load();
    return worked;
  };

  const remove = ({ id, username: name }: AccountRecord) =>
    confirmAction({
      title: t(Safety.deleteRecordTitle, { name }),
      content: t(Safety.deleteRecordBody),
      okText: t(Operator.deleteForGood),
      cancelText: t(Data.cancel),
      danger: true,
      onOk: async () => {
        const worked = await run(
          () => platformApi.deleteAccountRecord(id),
          t(Safety.deleteRecordDone, { name }),
        );
        if (worked) load();
        return worked;
      },
    });

  const columns: DataColumn<AccountRecord>[] = [
    {
      title: t(Operator.account),
      key: 'account',
      width: '24%',
      narrow: 'lead',
      render: (_, { username, createdAt }) => (
        <span className={styles.stack}>
          <strong>
            <bdi>{username}</bdi>
          </strong>
          <span>{formatWhen(createdAt)}</span>
        </span>
      ),
    },
    {
      title: t(Safety.why),
      key: 'why',
      narrow: 'block',
      render: (_, { kind, cause, note }) => (
        <span className={styles.stack}>
          <strong>{t(Safety.Kinds[kind])}</strong>
          {note && (
            <span>
              <bdi>{note}</bdi>
            </span>
          )}
          <span className={styles.reporter}>{t(Safety.Causes[cause])}</span>
        </span>
      ),
    },
    {
      title: t(Safety.keptUntil),
      key: 'until',
      width: '9rem',
      render: (_, { keepUntil }) => <span className={pages.meta}>{formatDateOnly(keepUntil)}</span>,
    },
    {
      key: 'actions',
      width: '8.5rem',
      narrow: 'actions',
      render: (_, record) => (
        <RowActions>
          <RowAction
            icon={Download04Icon}
            label={t(Safety.download, { name: record.username })}
            href={`/api/admin/platform/records/${encodeURIComponent(record.id)}/download`}
            download
          />
          <RowAction
            icon={Calendar03Icon}
            label={t(Safety.keepLonger, { name: record.username })}
            onClick={() => setExtending(record)}
          />
          <RowAction
            danger
            icon={Delete02Icon}
            label={t(Safety.deleteRecord, { name: record.username })}
            onClick={() => remove(record)}
          />
        </RowActions>
      ),
    },
  ];

  return (
    <>
      <PageHeader title={t(Safety.records)} description={t(Safety.recordsHint)} />
      <Panel flush>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={rows}
            loading={isLoading}
            rowKey="id"
            pagination={pagination}
            empty={
              <EmptyState
                icon={<Icon icon={Archive02Icon} size={20} />}
                title={t(Safety.noRecords)}
              >
                {t(Safety.noRecordsHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
      {extending && (
        <KeepLongerDialog
          record={extending}
          onClose={() => setExtending(null)}
          onKeep={until => extend(extending, until)}
        />
      )}
    </>
  );
};
