import { FC, useContext, useEffect, useState } from 'react';
import Link from 'next/link';
import { getUnixTime } from 'date-fns';
import { Button } from 'antd';
import {
  ArrowUpRight01Icon,
  CheckmarkCircle02Icon,
  StopCircleIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { fetchData, VIEWERS_OVER_TIME } from '../../../utils/apis';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Sparkline } from '../../charts/Sparkline';
import { Icon } from '../../ui/Icon/Icon';
import { RollingNumber } from '../../ui/RollingNumber/RollingNumber';
import { LogTable } from '../LogTable';
import { StreamHealthOverview } from '../StreamHealthOverview';
import { Uptime } from '../shell/Uptime';
import { useStreamEnd } from '../shell/useStreamEnd';
import { EmptyState, Metric, MetricGroup, Panel } from '../ui/AdminPage';
import { SignalPanel } from './SignalPanel';
import { StreamPreview } from './StreamPreview';
import { formatNumber, formatWhen } from '../data/formatWhen';
import styles from './LiveOverview.module.scss';

const { EndStream, Home } = Localization.Admin;
// The server samples the audience every two minutes.
const AUDIENCE_INTERVAL = 60 * 1000;

export const LiveOverview: FC<{ logs: object[] }> = ({ logs }) => {
  const { t } = useTranslation();
  const {
    broadcaster,
    viewerCount,
    sessionPeakViewerCount,
    overallPeakViewerCount,
    streamTitle,
    serverConfig,
  } = useContext(ServerStatusContext);
  const { endStream } = useStreamEnd();
  const [audience, setAudience] = useState<number[]>([]);

  useEffect(() => {
    const load = async () => {
      try {
        const result = await fetchData(
          `${VIEWERS_OVER_TIME}?windowStart=${getUnixTime(new Date(broadcaster.time))}`,
        );
        setAudience((result ?? []).map(point => point.value));
      } catch (error) {
        console.log('==== error', error);
      }
    };
    load();
    const interval = setInterval(load, AUDIENCE_INTERVAL);
    return () => clearInterval(interval);
  }, [broadcaster.time]);

  return (
    <div className="home-container">
      <h1 className={styles.heading}>{t(Localization.Admin.Nav.home)}</h1>
      <section className={styles.hero}>
        <div className={styles.screen}>
          <StreamPreview />
        </div>
        <div className={styles.readout}>
          <StreamHealthOverview />
          <div className={styles.about}>
            <div className={styles.show}>
              <p className={styles.showTitle}>
                {serverConfig.instanceDetails.streamTitle || streamTitle}
              </p>
            </div>
            <a href="/" target="_blank" rel="noopener noreferrer" className={styles.open}>
              {t(Home.openPage)}
              <Icon icon={ArrowUpRight01Icon} size={14} mirrors />
            </a>
            <Button icon={<Icon icon={StopCircleIcon} size={16} />} onClick={endStream}>
              {t(EndStream.action)}
            </Button>
          </div>
        </div>
      </section>

      <MetricGroup>
        <Metric
          label={t(Home.viewers)}
          value={<RollingNumber value={viewerCount} />}
          chart={<Sparkline values={audience} color="var(--ui-series-1)" />}
        />
        <Metric
          label={t(Home.peak)}
          value={<RollingNumber value={sessionPeakViewerCount} />}
          note={
            sessionPeakViewerCount >= overallPeakViewerCount && sessionPeakViewerCount > 0
              ? t(Home.peakRecord)
              : t(Home.peakNote, { count: formatNumber(overallPeakViewerCount) })
          }
        />
        <Metric
          label={t(Home.uptime)}
          value={<Uptime since={broadcaster.time} />}
          note={t(Home.started, { time: formatWhen(broadcaster.time) })}
        />
        <Metric
          label={t(Home.inbound)}
          value={
            broadcaster.streamDetails?.videoBitrate ? (
              <>
                <RollingNumber value={broadcaster.streamDetails.videoBitrate} />
                <span className={styles.unit}>kbps</span>
              </>
            ) : (
              t(Home.unknown)
            )
          }
          note={t(Home.inboundNote)}
        />
      </MetricGroup>

      <div className={styles.columns}>
        <SignalPanel />
        <Panel
          title={t(Home.warnings)}
          flush
          actions={
            <Link href="/admin/logs" className={styles.quiet}>
              {t(Home.allLogs)}
            </Link>
          }
        >
          {logs?.length ? (
            <LogTable logs={logs} initialPageSize={3} compact />
          ) : (
            <EmptyState
              icon={<Icon icon={CheckmarkCircle02Icon} size={20} />}
              title={t(Home.noWarnings)}
            >
              {t(Home.noWarningsHint)}
            </EmptyState>
          )}
        </Panel>
      </div>
    </div>
  );
};
