import { FC, useCallback, useEffect, useRef, useState } from 'react';
import cn from 'classnames';
import { Analytics01Icon } from '@hugeicons/core-free-icons';
import { Broadcast, CreatorStats } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { DataColumn, DataTable } from '../../admin/data/DataTable';
import { EmptyState, PageHeader, Panel } from '../../admin/ui/AdminPage';
import SegmentedControl from '../../arc/segmented-control/segmented-control';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import { Button } from '../Button/Button';
import { LoadFailed } from '../discover/Notice/Notice';
import { useSession } from '../session';
import { useCategoryName } from '../useCategoryName';
import { useNumbers } from '../useNumbers';
import { DayChart } from './DayChart';
import { useFormats } from './useFormats';
import styles from './AnalyticsPage.module.scss';

const { Creator, Shell } = Localization.Platform;

const PERIODS = [7, 30, 90];
const DAY = 1440;

const minutesOf = ({ startedAt, endedAt }: Broadcast) =>
  Math.round(
    ((endedAt ? new Date(endedAt).getTime() : Date.now()) - new Date(startedAt).getTime()) / 60_000,
  );

// The statistics only know the days that were asked for, the channel knows
// whether there ever was a stream.
const isNewChannel = async (username: string) => {
  try {
    const { channel } = await platformApi.getChannel(username);
    return !channel.isLive && !channel.lastLiveAt;
  } catch {
    return false;
  }
};

const PastStreams: FC<{ broadcasts: Broadcast[] }> = ({ broadcasts }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();
  const nameOf = useCategoryName();

  const columns: DataColumn<Broadcast>[] = [
    {
      title: t(Creator.stream),
      key: 'title',
      narrow: 'block',
      render: (_, { title, category }) => (
        <span className={styles.stream}>
          <strong>{title ? <bdi>{title}</bdi> : t(Creator.stream)}</strong>
          {category && <span>{nameOf(category)}</span>}
        </span>
      ),
    },
    {
      title: t(Creator.started),
      key: 'started',
      narrow: 'block',
      className: styles.quiet,
      render: (_, { startedAt }) => <time dateTime={startedAt}>{formats.dateTime(startedAt)}</time>,
    },
    {
      title: t(Creator.length),
      key: 'length',
      narrow: 'block',
      className: cn(styles.quiet, styles.last),
      render: (_, broadcast) =>
        broadcast.endedAt ? (
          formats.minutes(minutesOf(broadcast))
        ) : (
          <span className={styles.live}>{t(Shell.live)}</span>
        ),
    },
    {
      title: t(Creator.average),
      key: 'average',
      align: 'end',
      className: styles.number,
      render: (_, { averageViewers }) => numbers.exact(averageViewers),
    },
    {
      title: t(Creator.peak),
      key: 'peak',
      align: 'end',
      className: cn(styles.number, styles.last),
      render: (_, { peakViewers }) => numbers.exact(peakViewers),
    },
  ];

  return (
    <DataTable
      className={styles.streams}
      columns={columns}
      dataSource={broadcasts}
      rowKey="id"
      empty={<p className={styles.none}>{t(Creator.noStreams)}</p>}
    />
  );
};

// How the channel did in the last days.
export const AnalyticsPage: FC = () => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();
  const { username } = useSession().account;
  const [days, setDays] = useState(PERIODS[1]);
  const [stats, setStats] = useState<CreatorStats | null>(null);
  const [isNew, setIsNew] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<unknown>(null);

  const latest = useRef(0);
  const load = useCallback(async () => {
    latest.current += 1;
    const mine = latest.current;
    setIsLoading(true);
    setError(null);
    try {
      const answer = await platformApi.getCreatorStats({ days });
      const isEmpty = answer.broadcasts.length === 0 && answer.followerCount === 0;
      const isUnused = isEmpty && (await isNewChannel(username));
      if (mine === latest.current) {
        setStats(answer);
        setIsNew(isUnused);
      }
    } catch (problem) {
      if (mine === latest.current) setError(problem);
    }
    if (mine === latest.current) setIsLoading(false);
  }, [days, username]);

  useEffect(() => {
    load();
  }, [load]);

  const header = (
    <PageHeader
      title={t(Creator.analytics)}
      actions={
        <SegmentedControl
          label={t(Creator.period)}
          value={String(days)}
          onValueChange={value => setDays(Number(value))}
          options={PERIODS.map(period => ({
            value: String(period),
            label: formats.span(period * DAY),
          }))}
        />
      }
    />
  );

  if (error) {
    return (
      <>
        {header}
        <LoadFailed error={error} retry={load} />
      </>
    );
  }
  if (!stats) {
    return (
      <>
        {header}
        <div className={styles.loading}>
          <Loader />
        </div>
      </>
    );
  }

  // Days of zeros say less than a sentence does.
  if (isNew) {
    return (
      <>
        <PageHeader title={t(Creator.analytics)} />
        <Panel>
          <EmptyState
            icon={<Icon icon={Analytics01Icon} size={20} />}
            title={t(Creator.noStats)}
            action={
              <Button href="/dashboard" variant="primary">
                {t(Shell.goLive)}
              </Button>
            }
          >
            {t(Creator.noStatsHint)}
          </EmptyState>
        </Panel>
      </>
    );
  }

  const figures = [
    { label: t(Creator.averageViewers), value: numbers.exact(stats.averageViewers) },
    { label: t(Creator.peak), value: numbers.exact(stats.peakViewers) },
    { label: t(Creator.timeLive), value: formats.minutes(stats.minutesLive) },
    {
      label: t(Creator.newFollowers),
      value: numbers.exact(stats.newFollowers),
      note: t(Creator.followersTotal, { count: numbers.exact(stats.followerCount) }),
    },
  ];

  return (
    <>
      {header}
      <div className={styles.page} data-loading={isLoading || undefined}>
        <dl className={styles.figures}>
          {figures.map(({ label, value, note }) => (
            <div key={label}>
              <dt>{label}</dt>
              <dd>
                {value} {note && <span>{note}</span>}
              </dd>
            </div>
          ))}
        </dl>
        <div className={styles.charts}>
          <Panel title={t(Creator.viewersPerDay)}>
            <DayChart label={t(Creator.viewersPerDay)} days={stats.viewers} tone="audience" />
          </Panel>
          <Panel title={t(Creator.followersPerDay)}>
            <DayChart label={t(Creator.followersPerDay)} days={stats.followers} tone="followers" />
          </Panel>
        </div>
        <Panel title={t(Creator.pastStreams)} flush>
          <PastStreams broadcasts={stats.broadcasts} />
        </Panel>
      </div>
    </>
  );
};
