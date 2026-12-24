import { Alert } from 'antd';
import { FC, ReactElement, ReactNode, useEffect, useState } from 'react';
import { Activity01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { fetchData, FETCH_INTERVAL, API_STREAM_HEALTH_METRICS } from '../../utils/apis';
import { Localization } from '../../types/localization';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { ServerWarningList } from '../../components/admin/warnings/ServerWarnings';
import { StreamHealthOverview } from '../../components/admin/StreamHealthOverview';
import {
  EmptyState,
  Metric,
  MetricGroup,
  PageHeader,
  Panel,
} from '../../components/admin/ui/AdminPage';
import {
  ChartSeries,
  TimedValue,
  TimeSeriesChart,
  TimeSeriesChartProps,
} from '../../components/charts/TimeSeriesChart';
import { Icon } from '../../components/ui/Icon/Icon';
import { Loader } from '../../components/ui/Loader/Loader';
import { RollingNumber } from '../../components/ui/RollingNumber/RollingNumber';
import styles from '../../components/admin/overview/monitoring.module.scss';

type VideoMetrics = {
  errors: TimedValue[];
  qualityVariantChanges: TimedValue[];
  highestLatency: TimedValue[];
  medianLatency: TimedValue[];
  lowestLatency: TimedValue[];
  medianSegmentDownloadDuration: TimedValue[];
  maximumSegmentDownloadDuration: TimedValue[];
  minimumSegmentDownloadDuration: TimedValue[];
  minPlayerBitrate: TimedValue[];
  medianPlayerBitrate: TimedValue[];
  maxPlayerBitrate: TimedValue[];
  availableBitrates: number[];
  segmentLength: number;
};

const { StreamHealth: S } = Localization.Admin;

const TROUBLE = 'var(--ui-series-3)';
const TYPICAL = 'var(--ui-series-2)';
const BEST = 'var(--ui-series-4)';
const LIMIT = 'var(--ui-text-2)';

const last = (values?: TimedValue[]) => values?.at(-1)?.value || 0;

// The server records zero when no player reported a value. Drawn as zero it
// would read as perfect latency or a dead connection, so it is left out.
const measured = (values?: TimedValue[]) => (values ?? []).filter(item => item.value > 0);

const level = (along: TimedValue[], value: number) =>
  along.length > 1 ? [along[0], along[along.length - 1]].map(({ time }) => ({ time, value })) : [];

type HealthChartProps = {
  title: string;
  description: string;
  advice: string;
  alert?: ReactNode;
  series: ChartSeries[];
} & Pick<TimeSeriesChartProps, 'unit' | 'logarithmic' | 'downloadName'>;

const HealthChart: FC<HealthChartProps> = ({
  title,
  description,
  advice,
  alert,
  series,
  ...chart
}) => (
  <Panel inset title={title} description={description}>
    {alert}
    <TimeSeriesChart height={240} series={series} {...chart} />
    <p className={styles.advice}>{advice}</p>
  </Panel>
);

const StreamHealth = () => {
  const { t } = useTranslation();
  const [metrics, setMetrics] = useState<VideoMetrics | null>(null);
  const [failure, setFailure] = useState('');

  useEffect(() => {
    const load = async () => {
      try {
        setMetrics(await fetchData(API_STREAM_HEALTH_METRICS));
        setFailure('');
      } catch (error) {
        console.error(error);
        setFailure(error.message);
      }
    };
    load();
    const interval = setInterval(load, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  const header = (
    <>
      <PageHeader title={t(S.title)} description={t(S.description)} />
      <ServerWarningList />
    </>
  );

  if (!metrics && !failure) {
    return (
      <>
        {header}
        <Loader />
      </>
    );
  }

  if (!metrics) {
    return (
      <>
        {header}
        <Alert type="error" showIcon title={t(S.loadFailed)} description={failure} />
      </>
    );
  }

  const { errors, qualityVariantChanges, availableBitrates, segmentLength } = metrics;
  const speeds = {
    min: measured(metrics.minPlayerBitrate),
    median: measured(metrics.medianPlayerBitrate),
    max: measured(metrics.maxPlayerBitrate),
  };
  const downloads = {
    min: measured(metrics.minimumSegmentDownloadDuration),
    median: measured(metrics.medianSegmentDownloadDuration),
    max: measured(metrics.maximumSegmentDownloadDuration),
  };
  const latency = {
    min: measured(metrics.lowestLatency),
    median: measured(metrics.medianLatency),
    max: measured(metrics.highestLatency),
  };

  const recentErrors = (errors ?? []).slice(-5).reduce((sum, item) => sum + Number(item.value), 0);
  const hasMeasurements =
    speeds.median.length > 0 ||
    downloads.median.length > 0 ||
    latency.median.length > 0 ||
    (errors ?? []).some(item => item.value > 0);

  if (!hasMeasurements) {
    return (
      <>
        {header}
        <Panel>
          <EmptyState icon={<Icon icon={Activity01Icon} size={20} />} title={t(S.emptyTitle)}>
            {t(S.empty)}
          </EmptyState>
        </Panel>
      </>
    );
  }

  const currentSpeed = last(metrics.minPlayerBitrate);
  const currentDownload = last(metrics.medianSegmentDownloadDuration);
  const currentLatency =
    (last(metrics.highestLatency) + last(metrics.medianLatency) + last(metrics.lowestLatency)) / 3;
  // Leaves some of the segment's playing time for everything but the download.
  const downloadLimit = segmentLength - 0.3;
  const lowestQuality = availableBitrates?.length ? Math.min(...availableBitrates) : 0;
  const tooSlow = currentSpeed > 0 && currentSpeed < lowestQuality;
  const downloadsLate = currentDownload > downloadLimit;

  const reading = (value: number, unit: string, decimals = 0) =>
    value > 0 ? (
      <>
        <RollingNumber value={value} decimals={decimals} />
        <span className={styles.unit}>{unit}</span>
      </>
    ) : (
      <span className={styles.quietValue}>{t(S.notMeasured)}</span>
    );

  return (
    <>
      {header}
      <Panel>
        <StreamHealthOverview showTroubleshootButton={false} />
      </Panel>

      <MetricGroup>
        <Metric
          label={t(S.slowestSpeed)}
          value={reading(currentSpeed, 'kbps')}
          tone={tooSlow ? 'error' : undefined}
          note={lowestQuality > 0 && t(S.lowestQuality, { bitrate: lowestQuality })}
        />
        <Metric
          label={t(S.downloadTime)}
          value={reading(currentDownload, t(S.seconds), 2)}
          tone={downloadsLate ? 'error' : undefined}
          note={t(S.downloadTimeNote, { seconds: downloadLimit.toFixed(1) })}
        />
        <Metric
          label={t(S.latency)}
          value={reading(currentLatency, t(S.seconds), 1)}
          note={t(S.latencyNote)}
        />
        <Metric
          label={t(S.recentErrors)}
          value={<RollingNumber value={recentErrors} />}
          tone={recentErrors > 0 ? 'warning' : undefined}
          note={t(S.recentErrorsNote)}
        />
      </MetricGroup>
      <p className={styles.scope}>{t(S.scope)}</p>

      <HealthChart
        title={t(S.speedTitle)}
        description={t(S.speed)}
        advice={t(S.speedFix)}
        alert={
          tooSlow && (
            <Alert
              className={styles.alert}
              type="error"
              showIcon
              title={t(S.lowBandwidth)}
              description={t(S.lowBandwidthHint, { speed: currentSpeed, bitrate: lowestQuality })}
            />
          )
        }
        unit="kbps"
        logarithmic
        downloadName="connection-speed"
        series={[
          { name: t(S.slowest), color: TROUBLE, fill: 'hatched', data: speeds.min },
          { name: t(S.typical), color: TYPICAL, fill: 'none', data: speeds.median },
          { name: t(S.fastest), color: BEST, fill: 'none', data: speeds.max },
          ...(availableBitrates ?? []).map(bitrate => ({
            name: t(S.available, { bitrate }),
            color: LIMIT,
            fill: 'none' as const,
            dashed: true,
            data: level(speeds.min, bitrate),
          })),
        ]}
      />

      <HealthChart
        title={t(S.downloadsTitle)}
        description={t(S.downloads)}
        advice={t(S.downloadsFix)}
        alert={
          downloadsLate && (
            <Alert
              className={styles.alert}
              type="error"
              showIcon
              title={t(S.slowDownloads)}
              description={t(S.slowDownloadsHint)}
            />
          )
        }
        unit={t(S.seconds)}
        downloadName="segment-downloads"
        series={[
          { name: t(S.slowest), color: TROUBLE, fill: 'hatched', data: downloads.max },
          { name: t(S.typical), color: TYPICAL, fill: 'dotted', data: downloads.median },
          { name: t(S.fastest), color: BEST, fill: 'none', data: downloads.min },
          {
            name: t(S.limit),
            color: LIMIT,
            fill: 'none',
            dashed: true,
            data: level(downloads.median, downloadLimit),
          },
        ]}
      />

      <HealthChart
        title={t(S.errorsTitle)}
        description={t(S.errors)}
        advice={t(S.errorsFix)}
        downloadName="errors"
        series={[
          {
            name: t(S.errorCount),
            color: 'var(--ui-error)',
            fill: 'hatched',
            data: errors ?? [],
          },
          {
            name: t(S.qualityChanges),
            color: TYPICAL,
            fill: 'dotted',
            data: qualityVariantChanges ?? [],
          },
        ]}
      />

      <HealthChart
        title={t(S.latencyTitle)}
        description={t(S.latencyDescription)}
        advice={t(S.latencyFix)}
        unit={t(S.seconds)}
        downloadName="latency"
        series={[
          { name: t(S.highest), color: TROUBLE, fill: 'hatched', data: latency.max },
          { name: t(S.typical), color: TYPICAL, fill: 'dotted', data: latency.median },
          { name: t(S.lowest), color: BEST, fill: 'none', data: latency.min },
        ]}
      />
    </>
  );
};

StreamHealth.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default StreamHealth;
