import { FC } from 'react';
import { Clock04Icon } from '@hugeicons/core-free-icons';
import { AdminAction } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization, LocalizationKey } from '../../../types/localization';
import { formatDateOnly } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { LoadFailed } from '../data/LoadFailed';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { usePages } from './usePages';
import pages from '../data/pages.module.scss';
import styles from './platform.module.scss';

const { Creator, Operator, Safety } = Localization.Platform;
const { SignIn } = Localization.Admin;

const PAGE_SIZE = 50;

// The settings by the names that the server writes down, see changedSettings in
// webserver/handlers/platform/adminSafety.go.
const SETTINGS: Record<string, LocalizationKey> = {
  signupsOpen: Operator.signups,
  maxLiveChannels: Operator.liveLimit,
  streamServerUrl: Operator.streamServer,
  smtpHost: Operator.mailServer,
  smtpPort: Operator.port,
  smtpUsername: Creator.username,
  smtpPassword: SignIn.password,
  smtpFrom: Operator.sender,
  smtpSecurity: Operator.encryption,
  'operator.name': Operator.legalName,
  'operator.address': Operator.postalAddress,
  'operator.contact': Operator.contact,
  'operator.law': Operator.law,
  'operator.privacyPerson': Operator.privacyPerson,
  'operator.privacyContact': Operator.privacyContact,
};

// What the operator did, the latest first.
export const HistoryPage: FC = () => {
  const { t } = useTranslation();
  const { rows, isLoading, failed, load, pagination } = usePages<AdminAction>(async query => {
    const { total, actions } = await platformApi.getAdminActions(query);
    return { total, rows: actions };
  }, PAGE_SIZE);

  const noteOf = ({ action, note }: AdminAction) => {
    if (action === 'record_extended') return formatDateOnly(note);
    if (action !== 'settings_changed') return note;
    return note
      .split(', ')
      .map(name => (SETTINGS[name] ? t(SETTINGS[name]) : name))
      .join(', ');
  };

  const columns: DataColumn<AdminAction>[] = [
    {
      title: t(Safety.what),
      key: 'what',
      narrow: 'lead',
      render: (_, entry) => (
        <span className={styles.stack}>
          <strong>
            {Safety.Actions[entry.action as keyof typeof Safety.Actions]
              ? t(Safety.Actions[entry.action as keyof typeof Safety.Actions])
              : entry.action}
          </strong>
          {entry.note && <span>{noteOf(entry)}</span>}
        </span>
      ),
    },
    {
      title: t(Safety.about),
      key: 'about',
      width: '28%',
      render: (_, { target }) => target && <span className={styles.value}>{target}</span>,
    },
    {
      title: t(Safety.from),
      key: 'from',
      width: '22%',
      render: (_, { ipAddress }) => (
        <span className={styles.value}>
          <span className={pages.meta}>{ipAddress}</span>
        </span>
      ),
    },
    {
      title: t(Safety.when),
      key: 'when',
      width: '10rem',
      render: (_, { createdAt }) => <span className={pages.meta}>{formatWhen(createdAt)}</span>,
    },
  ];

  return (
    <>
      <PageHeader title={t(Safety.history)} description={t(Safety.historyHint)} />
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
              <EmptyState icon={<Icon icon={Clock04Icon} size={20} />} title={t(Safety.noHistory)}>
                {t(Safety.noHistoryHint)}
              </EmptyState>
            }
          />
        )}
      </Panel>
    </>
  );
};
