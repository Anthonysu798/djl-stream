import { useState, useEffect, useContext, ReactElement } from 'react';
import { Alert, Button } from 'antd';
import { getUnixTime, sub } from 'date-fns';
import { Analytics01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import SegmentedControl from '../../components/arc/segmented-control/segmented-control';
import { TimedValue, TimeSeriesChart } from '../../components/charts/TimeSeriesChart';
import {
  EmptyState,
  Metric,
  MetricGroup,
  PageHeader,
  Panel,
} from '../../components/admin/ui/AdminPage';
import { PlaybackClientTable } from '../../components/admin/PlaybackClientTable';
import { Icon } from '../../components/ui/Icon/Icon';
import { Loader } from '../../components/ui/Loader/Loader';
import { RollingNumber } from '../../components/ui/RollingNumber/RollingNumber';
import { ServerStatusContext } from '../../utils/server-status-context';
import { VIEWERS_OVER_TIME, PLAYBACK_CLIENT_DETAILS, fetchData } from '../../utils/apis';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Localization } from '../../types/localization';
import { formatNumber } from '../../components/admin/data/formatWhen';
import styles from '../../components/admin/overview/monitoring.module.scss';

const FETCH_INTERVAL = 60 * 1000; // 1 min
const PLAYBACK_FETCH_INTERVAL = 15 * 1000; // 15 sec

const { ViewerInfo: V, PlaybackClients } = Localization.Admin;

const RANGES = [
  { key: '12h', label: V.range12Hours, span: { hours: 12 } },
  { key: '24h', label: V.range24Hours, span: { hours: 24 } },
  { key: '7d', label: V.range7Days, span: { days: 7 } },
  { key: '30d', label: V.range30Days, span: { days: 30 } },
  { key: '3m', label: V.range3Months, span: { months: 3 } },
  { key: '6m', label: V.range6Months, span: { months: 6 } },
];
const STREAM = 'stream';

export default function ViewersOverTime() {
  const { t } = useTranslation();
  const { online, broadcaster, viewerCount, overallPeakViewerCount, sessionPeakViewerCount } =
    useContext(ServerStatusContext);
  const streamStart = online ? broadcaster?.time : undefined;

  const [chosenRange, setRange] = useState('');
  // The stream that is on is the interesting period, until another is chosen.
  const range = chosenRange || (streamStart ? STREAM : '12h');
  const [audience, setAudience] = useState<TimedValue[] | null>(null);
  const [period, setPeriod] = useState<[number, number]>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [attempt, setAttempt] = useState(0);
  const [playbackClients, setPlaybackClients] = useState([]);

  // The stream this period belonged to has ended.
  useEffect(() => {
    if (chosenRange === STREAM && !streamStart) setRange('');
  }, [chosenRange, streamStart]);

  // Playback health describes what viewers are experiencing right now, and
  // a client's measurements expire a minute after it stops playing, so this
  // polls faster than the viewer count chart above it.
  useEffect(() => {
    if (!online) {
      setPlaybackClients([]);
      return undefined;
    }
    const load = async () => {
      try {
        setPlaybackClients(await fetchData(PLAYBACK_CLIENT_DETAILS));
      } catch (e) {
        console.log('==== error', e);
      }
    };
    load();
    const interval = setInterval(load, PLAYBACK_FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, [online]);

  useEffect(() => {
    let current = true;
    const load = async () => {
      const span = RANGES.find(item => item.key === range)?.span;
      const start = span ? sub(new Date(), span) : new Date(streamStart);
      try {
        const result = await fetchData(`${VIEWERS_OVER_TIME}?windowStart=${getUnixTime(start)}`);
        if (!current) return;
        setAudience(result ?? []);
        setPeriod([start.getTime(), Date.now()]);
        setError('');
      } catch (e) {
        if (current) setError(e.message);
      } finally {
        if (current) setLoading(false);
      }
    };
    setLoading(true);
    load();
    const interval = online ? setInterval(load, FETCH_INTERVAL) : undefined;
    return () => {
      current = false;
      clearInterval(interval);
    };
  }, [online, range, streamStart, attempt]);

  const values = (audience ?? []).map(item => item.value);
  const average = values.length ? values.reduce((sum, value) => sum + value, 0) / values.length : 0;

  return (
    <>
      <PageHeader title={t(V.title)} description={t(V.description)} />

      <MetricGroup>
        {online && (
          <Metric label={t(V.currentViewers)} value={<RollingNumber value={viewerCount} />} />
        )}
        <Metric
          label={t(online ? V.maxViewersThisStream : V.maxViewersLastStream)}
          value={<RollingNumber value={sessionPeakViewerCount} />}
        />
        <Metric label={t(V.maxViewers)} value={<RollingNumber value={overallPeakViewerCount} />} />
        <Metric
          label={t(V.average)}
          value={<RollingNumber value={average} decimals={average > 0 && average < 10 ? 1 : 0} />}
          note={
            values.length > 0 && t(V.peakInPeriod, { count: formatNumber(Math.max(...values)) })
          }
        />
      </MetricGroup>

      <Panel
        inset
        title={t(V.audience)}
        description={t(V.audienceDescription)}
        actions={
          <SegmentedControl
            label={t(V.range)}
            value={range}
            onValueChange={setRange}
            options={[
              ...(streamStart ? [{ value: STREAM, label: t(V.rangeStream) }] : []),
              ...RANGES.map(item => ({ value: item.key, label: t(item.label) })),
            ]}
          />
        }
      >
        {error && (
          <Alert
            className={styles.alert}
            type="error"
            showIcon
            title={t(V.loadFailed)}
            description={error}
            action={
              <Button size="small" onClick={() => setAttempt(attempt + 1)}>
                {t(V.retry)}
              </Button>
            }
          />
        )}
        <div className={styles.chart} data-loading={(loading && !!audience) || undefined}>
          {!audience && !error && <Loader />}
          {audience?.length < 2 && (
            <EmptyState icon={<Icon icon={Analytics01Icon} size={20} />} title={t(V.chartNoData)}>
              {t(V.chartNoDataHint)}
            </EmptyState>
          )}
          {audience?.length > 1 && (
            <TimeSeriesChart
              key={range}
              sampled
              period={period}
              height={320}
              downloadName="viewers"
              series={[{ name: t(V.viewers), data: audience }]}
              formatValue={value => formatNumber(Math.round(value))}
            />
          )}
        </div>
      </Panel>

      {/* Rendered whether or not a stream is live. Offline it is an empty
          table, which is the honest answer to "who is watching" and keeps
          the section from vanishing when a streamer goes looking for it. */}
      <Panel flush title={t(PlaybackClients.title)} description={t(PlaybackClients.description)}>
        <PlaybackClientTable data={playbackClients} />
      </Panel>
    </>
  );
}

ViewersOverTime.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
