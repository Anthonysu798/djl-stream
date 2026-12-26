import { FC, useCallback, useEffect, useState } from 'react';
import { Button } from 'antd';
import { ArrowUpRight01Icon, Flag02Icon } from '@hugeicons/core-free-icons';
import { ChannelReport } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { RowAction, RowActions } from '../data/RowActions';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { SuspendDialog } from './SuspendDialog';
import { noticeSignedOut, usePlatformRequest } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Channel, Operator } = Localization.Platform;
const { Reasons } = Channel;

// What people reported and nobody has looked at yet.
export const ReportsPage: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  // Null until the server has answered.
  const [reports, setReports] = useState<ChannelReport[] | null>(null);
  const [failed, setFailed] = useState(false);
  const [suspending, setSuspending] = useState<ChannelReport | null>(null);
  const [busyId, setBusyId] = useState('');

  const load = useCallback(async () => {
    try {
      setReports(await platformApi.getPlatformReports());
      setFailed(false);
    } catch (error) {
      noticeSignedOut(error);
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const reasonOf = ({ reason }: ChannelReport) =>
    t(Reasons[reason as keyof typeof Reasons] ?? Reasons.other);

  const resolve = async ({ id }: ChannelReport) => {
    setBusyId(id);
    await run(() => platformApi.resolvePlatformReport(id), t(Operator.handledDone));
    await load();
    setBusyId('');
  };

  const suspend = async ({ id, accountId, channel }: ChannelReport, reason: string) => {
    const worked = await run(
      () => platformApi.suspendAccount(accountId, { reason }),
      t(Operator.suspendDone, { name: channel }),
    );
    if (worked) {
      // That is what the report asked for. If this fails, it stays in the list.
      await platformApi.resolvePlatformReport(id).catch(() => undefined);
      await load();
    }
    return worked;
  };

  const columns: DataColumn<ChannelReport>[] = [
    {
      title: t(Operator.channel),
      key: 'channel',
      width: '22%',
      narrow: 'lead',
      render: (_, report) => (
        <span className={styles.stack}>
          <a
            className={styles.link}
            href={`/${encodeURIComponent(report.channel)}/`}
            target="_blank"
            rel="noopener noreferrer"
          >
            {report.channel}
          </a>
          <span>{formatWhen(report.createdAt)}</span>
        </span>
      ),
    },
    {
      title: t(Localization.Admin.Users.banReason),
      key: 'reason',
      narrow: 'block',
      render: (_, report) => (
        <span className={styles.stack}>
          <strong>{reasonOf(report)}</strong>
          {report.details && <span>{report.details}</span>}
          <span className={styles.reporter}>
            {t(Operator.reportedBy, { name: report.reporter })}
          </span>
        </span>
      ),
    },
    {
      key: 'actions',
      width: '19rem',
      narrow: 'block',
      render: (_, report) => (
        <span className={styles.rowActions}>
          <RowActions pinned>
            <RowAction
              icon={ArrowUpRight01Icon}
              label={t(Operator.openChannel)}
              href={`/${encodeURIComponent(report.channel)}/`}
              target="_blank"
            />
          </RowActions>
          {/* The server's own channel has no account. */}
          {report.accountId && (
            <Button type="text" danger onClick={() => setSuspending(report)}>
              {t(Operator.suspend)}
            </Button>
          )}
          <Button loading={busyId === report.id} onClick={() => resolve(report)}>
            {t(Operator.markHandled)}
          </Button>
        </span>
      ),
    },
  ];

  return (
    <>
      <PageHeader title={t(Operator.reports)} description={t(Operator.reportsHint)} />
      <Panel flush>
        {failed ? (
          <LoadFailed onRetry={load} />
        ) : (
          <DataTable
            columns={columns}
            dataSource={reports ?? []}
            loading={!reports}
            rowKey="id"
            empty={
              <EmptyState icon={<Icon icon={Flag02Icon} size={20} />} title={t(Operator.noReports)}>
                {t(Operator.noReportsHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
      {suspending && (
        <SuspendDialog
          name={suspending.channel}
          initialReason={reasonOf(suspending)}
          onClose={() => setSuspending(null)}
          onSuspend={reason => suspend(suspending, reason)}
        />
      )}
    </>
  );
};
