import { Alert } from 'antd';
import { ReactElement, useEffect, useState } from 'react';
import { useTranslation } from 'next-export-i18n';
import { CpuIcon } from '@hugeicons/core-free-icons';
import { fetchData, FETCH_INTERVAL, HARDWARE_STATS } from '../../utils/apis';
import { Localization } from '../../types/localization';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { EmptyState, PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { Gauge, gaugeTone } from '../../components/admin/overview/Gauge';
import { TimedValue, TimeSeriesChart } from '../../components/charts/TimeSeriesChart';
import { Icon } from '../../components/ui/Icon/Icon';
import { Loader } from '../../components/ui/Loader/Loader';
import styles from '../../components/admin/overview/monitoring.module.scss';

type HardwareStats = { cpu: TimedValue[]; memory: TimedValue[]; disk: TimedValue[] };

const { HardwareInfo: H } = Localization.Admin;

// `warning` is where the server itself starts logging about it, see
// metrics/alerting.go.
const RESOURCES = [
  {
    key: 'cpu',
    warning: 85,
    critical: 95,
    fine: H.cpuFine,
    high: H.cpuHigh,
    color: 'var(--ui-series-2)',
    fill: 'gradient',
  },
  {
    key: 'memory',
    warning: 85,
    critical: 95,
    fine: H.memoryFine,
    high: H.memoryHigh,
    color: 'var(--ui-series-4)',
    fill: 'none',
  },
  {
    key: 'disk',
    warning: 90,
    critical: 97,
    fine: H.diskFine,
    high: H.diskHigh,
    color: 'var(--ui-series-3)',
    fill: 'none',
    dashed: true,
  },
] as const;

const statusKey = { ok: H.fine, warning: H.high, error: H.critical };

export default function HardwareInfo() {
  const { t } = useTranslation();
  const [stats, setStats] = useState<HardwareStats | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    const load = async () => {
      try {
        setStats(await fetchData(HARDWARE_STATS));
        setError('');
      } catch (e) {
        setError(e.message);
      }
    };
    load();
    const interval = setInterval(load, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  const header = <PageHeader title={t(H.title)} description={t(H.description)} />;
  const alert = error && (
    <Alert
      className={styles.alert}
      type="error"
      showIcon
      title={t(H.loadFailed)}
      description={error}
    />
  );

  if (!stats) {
    return (
      <>
        {header}
        {alert || <Loader />}
      </>
    );
  }

  if (!stats.cpu?.length) {
    return (
      <>
        {header}
        {alert}
        <Panel>
          <EmptyState icon={<Icon icon={CpuIcon} size={20} />} title={t(H.noDetails)}>
            {t(H.pleaseWait)}
          </EmptyState>
        </Panel>
      </>
    );
  }

  return (
    <>
      {header}
      {alert}
      <div className={styles.gauges}>
        {RESOURCES.map(({ key, warning, critical, fine, high }) => {
          const value = stats[key]?.at(-1)?.value;
          const tone = gaugeTone(value, warning, critical);
          return (
            <Gauge
              key={key}
              label={t(H[key])}
              value={value}
              warning={warning}
              critical={critical}
              status={t(statusKey[tone])}
            >
              {value !== undefined && t(tone === 'ok' ? fine : high)}
            </Gauge>
          );
        })}
      </div>
      <Panel inset title={t(H.history)} description={t(H.historyDescription)}>
        <TimeSeriesChart
          height={300}
          downloadName="hardware"
          formatValue={value => `${Math.round(value)}%`}
          series={RESOURCES.map(({ key, color, fill, ...item }) => ({
            name: t(H[key]),
            data: stats[key] ?? [],
            color,
            fill,
            dashed: 'dashed' in item,
          }))}
        />
      </Panel>
    </>
  );
}

HardwareInfo.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
