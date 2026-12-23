import { format, isValid, parseISO } from 'date-fns';
import { FC, useRef, useState } from 'react';
import { Button, message, Popconfirm } from 'antd';
import {
  ArrowDown01Icon,
  ArrowUp01Icon,
  CheckmarkCircle02Icon,
  Clock01Icon,
  StarIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { formatWhen } from '../data/formatWhen';
import { Peer } from '../data/Peer';
import { Pill } from '../data/Pill';
import { RowAction, RowActions } from '../data/RowActions';
import { useRowGlide } from '../data/useRowGlide';
import { EmptyState } from '../ui/AdminPage';
import styles from './FederatedServers.module.scss';

export interface FederatedServerData {
  id: number;
  iri: string;
  name?: string;
  displayName?: string;
  logoUrl?: string;
  isOnline: boolean;
  streamTitle?: string;
  lastStatusUpdate?: string;
  addedAt: string;
  followStatus?: string;
  priority?: number;
}

export interface FederatedServersTableProps {
  servers: FederatedServerData[];
  loading?: boolean;
  onRemove: (id: number) => Promise<void>;
  onReorder: (id: number, direction: 'up' | 'down') => Promise<void>;
}

const { FeaturedStreams: F } = Localization.Admin;

// Prefer the human-friendly display name, fall back to the federation
// username, then the address, so the column is never blank.
const serverLabel = (server: FederatedServerData): string =>
  server.displayName || server.name || server.iri.replace(/^https?:\/\//, '');

// Servers from before the follow status existed have none, and are listed.
const isAccepted = (server: FederatedServerData) => server.followStatus === 'accepted';
const isWaiting = (server: FederatedServerData) => server.followStatus && !isAccepted(server);

const formatDate = (value: string | undefined, write: (date: Date) => string) => {
  const date = value ? parseISO(value) : null;
  return date && isValid(date) ? write(date) : '';
};

export const FederatedServersTable: FC<FederatedServersTableProps> = ({
  servers,
  loading = false,
  onRemove,
  onReorder,
}) => {
  const { t } = useTranslation();
  const [removingId, setRemovingId] = useState<number | null>(null);
  const [reorderingId, setReorderingId] = useState<number | null>(null);

  // Accepted servers first, in the order viewers see them.
  const accepted = servers.filter(isAccepted);
  const sorted = [...accepted, ...servers.filter(server => !isAccepted(server))];

  const container = useRef<HTMLDivElement>(null);
  useRowGlide(container, sorted.map(({ id }) => id).join());

  const handleRemove = async (id: number) => {
    setRemovingId(id);
    try {
      await onRemove(id);
      message.success(t(F.streamUnfeaturedSuccess));
    } catch {
      message.error(t(F.failedToUnfeature));
    } finally {
      setRemovingId(null);
    }
  };

  const handleReorder = async (id: number, direction: 'up' | 'down') => {
    if (reorderingId !== null) return;
    setReorderingId(id);
    try {
      await onReorder(id, direction);
    } catch {
      message.error(t(F.failedToReorder));
    } finally {
      setReorderingId(null);
    }
  };

  const columns: DataColumn<FederatedServerData>[] = [
    {
      title: t(F.streamName),
      key: 'name',
      width: '32%',
      narrow: 'block',
      render: (_, server) => (
        <Peer
          name={serverLabel(server)}
          href={server.iri}
          image={server.logoUrl}
          detail={server.iri}
        />
      ),
    },
    {
      title: t(F.status),
      key: 'status',
      narrow: 'block',
      render: (_, server) => {
        // Nobody sees a server that has not accepted yet, so "Offline" would
        // be misleading.
        if (isWaiting(server)) {
          return (
            <Pill tone="warning" icon={Clock01Icon}>
              {t(F.pendingApproval)}
            </Pill>
          );
        }
        return (
          <span className={styles.status}>
            <Pill
              tone={server.isOnline ? 'ok' : 'neutral'}
              icon={server.isOnline ? CheckmarkCircle02Icon : undefined}
            >
              {t(server.isOnline ? F.online : F.offline)}
            </Pill>
            {/* An offline server still reports the title of its last stream. */}
            {server.isOnline && server.streamTitle && (
              <span className={styles.title}>{server.streamTitle}</span>
            )}
          </span>
        );
      },
    },
    {
      title: t(F.lastChecked),
      dataIndex: 'lastStatusUpdate',
      key: 'lastStatusUpdate',
      width: '9.5rem',
      render: value => (
        <span className={styles.when}>{formatDate(value, formatWhen) || t(F.never)}</span>
      ),
    },
    {
      title: t(F.added),
      dataIndex: 'addedAt',
      key: 'addedAt',
      width: '8.5rem',
      render: value => (
        <span className={styles.when}>{formatDate(value, date => format(date, 'PP'))}</span>
      ),
    },
    {
      key: 'actions',
      width: accepted.length > 1 ? '12rem' : '8rem',
      narrow: 'block',
      render: (_, server) => {
        const position = accepted.findIndex(({ id }) => id === server.id);
        return (
          <RowActions pinned>
            {accepted.length > 1 && position >= 0 && (
              <>
                <RowAction
                  icon={ArrowUp01Icon}
                  label={t(F.moveUp)}
                  disabled={position === 0}
                  onClick={() => handleReorder(server.id, 'up')}
                />
                <RowAction
                  icon={ArrowDown01Icon}
                  label={t(F.moveDown)}
                  disabled={position === accepted.length - 1}
                  onClick={() => handleReorder(server.id, 'down')}
                />
              </>
            )}
            <Popconfirm
              title={t(F.unfeatureConfirm, { name: serverLabel(server) })}
              okText={t(F.confirmYes)}
              cancelText={t(F.confirmNo)}
              placement="topRight"
              onConfirm={() => handleRemove(server.id)}
            >
              <Button danger type="text" size="small" loading={removingId === server.id}>
                {t(F.unfeatureButton)}
              </Button>
            </Popconfirm>
          </RowActions>
        );
      },
    },
  ];

  return (
    <div ref={container} className={styles.table}>
      <DataTable
        columns={columns}
        dataSource={sorted}
        rowKey="id"
        loading={loading}
        pagination={{ defaultPageSize: 10, showSizeChanger: true, hideOnSinglePage: true }}
        empty={
          <EmptyState icon={<Icon icon={StarIcon} size={20} />} title={t(F.noStreams)}>
            {t(F.noStreamsHint)}
          </EmptyState>
        }
      />
    </div>
  );
};
