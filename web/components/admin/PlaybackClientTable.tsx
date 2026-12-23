import { Tooltip } from 'antd';
import { SortOrder } from 'antd/lib/table/interface';
import { formatDistanceToNow } from 'date-fns';
import { FC } from 'react';
import cn from 'classnames';
import { UserMultiple02Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { PlaybackClient } from '../../types/playback';
import { Localization } from '../../types/localization';
import { Translation } from '../ui/Translation/Translation';
import { formatUAstring } from '../../utils/format';
import { Icon } from '../ui/Icon/Icon';
import { EmptyState } from './ui/AdminPage';
import { DataColumn, DataTable } from './data/DataTable';
import styles from './PlaybackClientTable.module.scss';

export type PlaybackClientTableProps = {
  data: PlaybackClient[];
};

// Shown instead of a number when a value was never measured for a client,
// which is different from it having been measured as zero.
const UNKNOWN = '-';

const formatNumber = (value: number | null | undefined, digits: number): string =>
  value === null || value === undefined
    ? UNKNOWN
    : value.toLocaleString(undefined, {
        minimumFractionDigits: digits,
        maximumFractionDigits: digits,
      });

// Keeps unknown values at the bottom in both directions. Ant Design
// negates the comparator for a descending sort, so the sentinel has to
// flip with it or a column of mostly-unmeasured clients fills its first
// screen with blanks.
const compareMeasurements = (
  a: number | null | undefined,
  b: number | null | undefined,
  sortOrder?: SortOrder,
): number => {
  const last = sortOrder === 'descend' ? -1 : 1;
  if (a === null || a === undefined) return b === null || b === undefined ? 0 : last;
  if (b === null || b === undefined) return -last;
  return a - b;
};
const playerStateLabel = (state: string | undefined) => {
  const translationKey = {
    p: Localization.Admin.PlaybackClients.playing,
    a: Localization.Admin.PlaybackClients.paused,
    w: Localization.Admin.PlaybackClients.buffering,
    k: Localization.Admin.PlaybackClients.seeking,
    e: Localization.Admin.PlaybackClients.ended,
  }[state || ''];

  const label = (
    <Translation
      translationKey={translationKey || Localization.Admin.PlaybackClients.unknownState}
      defaultText={
        {
          p: 'Playing',
          a: 'Paused',
          w: 'Buffering',
          k: 'Seeking',
          e: 'Ended',
        }[state || ''] || 'Unknown'
      }
    />
  );
  return (
    <span className={styles.state} data-state={state}>
      {label}
    </span>
  );
};

export const PlaybackClientTable: FC<PlaybackClientTableProps> = ({ data }) => {
  const { t } = useTranslation();

  const columns: DataColumn<PlaybackClient>[] = [
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.player}
          defaultText="Player"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.player),
      dataIndex: 'userAgent',
      key: 'userAgent',
      narrow: 'lead',
      width: '15rem',
      render: (userAgent: string, client: PlaybackClient) => {
        const { playback } = client;
        let tag = (
          <span className={styles.source}>
            <Translation
              translationKey={Localization.Admin.PlaybackClients.sourceUnknown}
              defaultText="No data"
            />
          </span>
        );

        if (playback?.measurementStatus === 'unmeasurable') {
          tag = (
            <Tooltip title={t(Localization.Admin.PlaybackClients.serverUnmeasurableDescription)}>
              <span className={styles.source} data-tone="warning">
                <Translation
                  translationKey={Localization.Admin.PlaybackClients.serverUnmeasurable}
                  defaultText="Server can't measure"
                />
              </span>
            </Tooltip>
          );
        } else if (playback) {
          tag = (
            <Tooltip
              title={t(Localization.Admin.PlaybackClients.lastMeasured, {
                age: formatDistanceToNow(new Date(playback.lastUpdate)),
              })}
            >
              <span className={styles.source}>
                {playback.source === 'client' ? (
                  <Translation
                    translationKey={Localization.Admin.PlaybackClients.sourceClient}
                    defaultText="Player reporting"
                  />
                ) : (
                  <Translation
                    translationKey={Localization.Admin.PlaybackClients.sourceServer}
                    defaultText="Server measuring"
                  />
                )}
              </span>
            </Tooltip>
          );
        }

        return (
          <div className={styles.player}>
            <span>{formatUAstring(userAgent)}</span>
            {tag}
          </div>
        );
      },
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.location}
          defaultText="Location"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.location),
      dataIndex: 'geo',
      key: 'geo',
      render: geo => (geo ? `${geo.regionName}, ${geo.countryCode}` : UNKNOWN),
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.watchTime}
          defaultText="Watch time"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.watchTime),
      dataIndex: 'firstSeen',
      key: 'firstSeen',
      defaultSortOrder: 'descend' as SortOrder,
      render: (time: string) => formatDistanceToNow(new Date(time)),
      sorter: (a: PlaybackClient, b: PlaybackClient) =>
        new Date(b.firstSeen).getTime() - new Date(a.firstSeen).getTime(),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.state}
          defaultText="State"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.state),
      key: 'playerState',
      render: (_, client: PlaybackClient) => playerStateLabel(client.playback?.playerState),
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.speed}
          defaultText="Speed (kbps)"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.speed),
      key: 'bandwidth',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) => formatNumber(client.playback?.bandwidthKbps, 0),
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(a.playback?.bandwidthKbps, b.playback?.bandwidthKbps, sortOrder),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.quality}
          defaultText="Quality (kbps)"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.quality),
      key: 'bitrate',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) => formatNumber(client.playback?.bitrateKbps, 0),
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(a.playback?.bitrateKbps, b.playback?.bitrateKbps, sortOrder),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.latency}
          defaultText="Latency (s)"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.latency),
      key: 'latency',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) => formatNumber(client.playback?.latencySeconds, 1),
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(a.playback?.latencySeconds, b.playback?.latencySeconds, sortOrder),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.segmentDownload}
          defaultText="Segment download (s)"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.segmentDownload),
      key: 'downloadDuration',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) => formatNumber(client.playback?.downloadSeconds, 2),
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(a.playback?.downloadSeconds, b.playback?.downloadSeconds, sortOrder),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.errors}
          defaultText="Errors"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.errors),
      key: 'errors',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) => {
        const errors = client.playback?.errorCount;
        if (errors === null || errors === undefined) {
          return UNKNOWN;
        }
        return <span className={errors > 0 ? styles.errors : undefined}>{errors}</span>;
      },
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(a.playback?.errorCount, b.playback?.errorCount, sortOrder),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
    {
      title: (
        <Translation
          translationKey={Localization.Admin.PlaybackClients.qualityChanges}
          defaultText="Quality changes"
        />
      ),
      label: t(Localization.Admin.PlaybackClients.qualityChanges),
      key: 'qualityVariantChanges',
      className: 'number-col',
      align: 'right',
      render: (_, client: PlaybackClient) =>
        formatNumber(client.playback?.qualityVariantChanges, 0),
      sorter: (a: PlaybackClient, b: PlaybackClient, sortOrder?: SortOrder) =>
        compareMeasurements(
          a.playback?.qualityVariantChanges,
          b.playback?.qualityVariantChanges,
          sortOrder,
        ),
      sortDirections: ['descend', 'ascend'] as SortOrder[],
    },
  ];

  if (!data?.length) {
    return (
      <EmptyState
        icon={<Icon icon={UserMultiple02Icon} size={20} />}
        title={t(Localization.Admin.PlaybackClients.empty)}
      >
        {t(Localization.Admin.PlaybackClients.emptyHint)}
      </EmptyState>
    );
  }

  return (
    <DataTable
      pagination={{ hideOnSinglePage: true }}
      className={cn('table-container', styles.table)}
      columns={columns}
      // Ten columns outgrow the page on most screens; they scroll inside the panel.
      scroll={{ x: 'max-content' }}
      dataSource={data}
      rowKey="clientID"
    />
  );
};
