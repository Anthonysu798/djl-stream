import { FC, useState } from 'react';
import { Button } from 'antd';
import { ArrowUpRight01Icon, Flag02Icon, UserAccountIcon } from '@hugeicons/core-free-icons';
import { REPORTS_CHANGED_EVENT } from '../../../hooks/useOpenReports';
import { ChannelReport } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { messageTextWithAddresses } from '../../../utils/messageText';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { Pill } from '../data/Pill';
import { RowAction, RowActions } from '../data/RowActions';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { HandleReportDialog } from './HandleReportDialog';
import { SuspendDialog } from './SuspendDialog';
import { usePages } from './usePages';
import { usePlatformRequest } from './usePlatformRequest';
import styles from './platform.module.scss';

const { Channel, Operator, Safety } = Localization.Platform;
const { Reasons } = Channel;

const PAGE_SIZE = 25;

// What people reported and nobody has looked at yet.
export const ReportsPage: FC = () => {
  const { t } = useTranslation();
  const run = usePlatformRequest();
  const [suspending, setSuspending] = useState<ChannelReport | null>(null);
  const [handling, setHandling] = useState<ChannelReport | null>(null);

  const { rows, isLoading, failed, load, pagination } = usePages<ChannelReport>(async query => {
    const { total, reports } = await platformApi.getPlatformReports(query);
    // The sidebar has their number.
    window.dispatchEvent(new Event(REPORTS_CHANGED_EVENT));
    return { total, rows: reports };
  }, PAGE_SIZE);

  // Empty for a message whose author had deleted their account.
  const nameOf = ({ username, channel, message }: ChannelReport) =>
    username || (message ? '' : channel);

  const reasonOf = ({ reason }: ChannelReport) =>
    t(Reasons[reason as keyof typeof Reasons] ?? Reasons.other);

  const duringOf = ({ broadcastTitle: title, broadcastStartedAt }: ChannelReport) => {
    if (!broadcastStartedAt) return undefined;
    const time = formatWhen(broadcastStartedAt);
    return title ? t(Safety.duringStream, { title, time }) : t(Safety.duringUntitled, { time });
  };

  const writtenIn = ({ channel, createdAt, message }: ChannelReport) => {
    const time = formatWhen(message.sentAt ?? createdAt);
    return channel
      ? t(Safety.messageIn, { name: channel, time })
      : t(Safety.messageInDeleted, { time });
  };

  const handle = async ({ id }: ChannelReport, note: string) => {
    const worked = await run(
      () => platformApi.resolvePlatformReport(id, { note }),
      t(Operator.handledDone),
    );
    if (worked) load();
    return worked;
  };

  const suspend = async ({ id, accountId, username }: ChannelReport, reason: string) => {
    const worked = await run(
      () => platformApi.suspendAccount(accountId, { reason }),
      t(Operator.suspendDone, { name: username }),
    );
    if (worked) {
      // That is what the report asked for. If this fails, it stays in the list.
      await platformApi.resolvePlatformReport(id, { note: reason }).catch(() => undefined);
      await load();
    }
    return worked;
  };

  const columns: DataColumn<ChannelReport>[] = [
    {
      title: t(Safety.reported),
      key: 'reported',
      width: '22%',
      narrow: 'lead',
      // Whom it is about, which for a message is not the owner of the channel.
      render: (_, report) => {
        const name = nameOf(report);
        return (
          <span className={styles.stack}>
            {name ? (
              <a
                className={styles.link}
                href={`/${encodeURIComponent(name)}/`}
                target="_blank"
                rel="noopener noreferrer"
              >
                {name}
              </a>
            ) : (
              <strong>{t(Safety.Actions.account_deleted)}</strong>
            )}
            <span>{report.message ? t(Safety.chatMessage) : t(Operator.channel)}</span>
            <span>{formatWhen(report.createdAt)}</span>
          </span>
        );
      },
    },
    {
      title: t(Localization.Admin.Users.banReason),
      key: 'reason',
      narrow: 'block',
      render: (_, report) => (
        <span className={styles.stack}>
          <span className={styles.states}>
            <strong>{reasonOf(report)}</strong>
            {report.urgent && <Pill tone="error">{t(Safety.urgent)}</Pill>}
            {report.suspended && <Pill tone="error">{t(Operator.suspended)}</Pill>}
          </span>
          {report.message && (
            <>
              <blockquote className={styles.message}>
                <bdi>{messageTextWithAddresses(report.message.html)}</bdi>
              </blockquote>
              <span className={styles.reporter}>{writtenIn(report)}</span>
              {report.message.hidden && (
                <span className={styles.reporter}>{t(Safety.messageWasHidden)}</span>
              )}
            </>
          )}
          {report.details && (
            <span>
              <bdi>{report.details}</bdi>
            </span>
          )}
          {report.broadcastStartedAt && <span className={styles.reporter}>{duringOf(report)}</span>}
          <span className={styles.reporter}>
            {report.reporter
              ? t(Operator.reportedBy, { name: report.reporter })
              : t(Safety.reporterGone)}
          </span>
        </span>
      ),
    },
    {
      key: 'actions',
      width: '21.5rem',
      narrow: 'block',
      render: (_, report) => (
        <span className={styles.rowActions}>
          <RowActions pinned>
            {report.channel && (
              <RowAction
                icon={ArrowUpRight01Icon}
                label={t(Operator.openChannel)}
                about={report.channel}
                href={`/${encodeURIComponent(report.channel)}/`}
                target="_blank"
              />
            )}
            {report.accountId && (
              <RowAction
                icon={UserAccountIcon}
                label={t(Safety.openAccount)}
                about={report.username}
                href={`/admin/platform/accounts/?id=${encodeURIComponent(report.accountId)}`}
              />
            )}
          </RowActions>
          {/* The server's own channel has no account, and that of an author can be gone. */}
          {report.accountId && !report.suspended && (
            <Button
              type="text"
              danger
              aria-label={`${t(Operator.suspend)}: ${report.username}`}
              onClick={() => setSuspending(report)}
            >
              {t(Operator.suspend)}
            </Button>
          )}
          <Button
            aria-label={`${t(Operator.markHandled)}: ${nameOf(report) || t(Safety.Actions.account_deleted)}`}
            onClick={() => setHandling(report)}
          >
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
            dataSource={rows}
            loading={isLoading}
            rowKey="id"
            pagination={pagination}
            empty={
              <EmptyState icon={<Icon icon={Flag02Icon} size={20} />} title={t(Operator.noReports)}>
                {t(Operator.noReportsHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
      {handling && (
        <HandleReportDialog
          onClose={() => setHandling(null)}
          onHandle={note => handle(handling, note)}
        />
      )}
      {suspending && (
        <SuspendDialog
          name={suspending.username}
          initialReason={reasonOf(suspending)}
          onClose={() => setSuspending(null)}
          onSuspend={reason => suspend(suspending, reason)}
        />
      )}
    </>
  );
};
