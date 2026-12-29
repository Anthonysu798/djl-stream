import { FC, useMemo, useState } from 'react';
import { Button, Input } from 'antd';
import { isToday } from 'date-fns';
import {
  Alert02Icon,
  AlertCircleIcon,
  ArrowDown01Icon,
  InformationCircleIcon,
  ScrollIcon,
  Search01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { CopyButton } from '../arc/copy-button/copy-button';
import SegmentedControl from '../arc/segmented-control/segmented-control';
import { Icon } from '../ui/Icon/Icon';
import { LinkedText } from '../ui/LinkedText/LinkedText';
import { EmptyState } from './ui/AdminPage';
import { formatExactly, formatMoment } from './data/formatWhen';
import styles from './LogTable.module.scss';

export type LogEntry = { time: string; level: string; message: string };

export type LogTableProps = {
  logs: object[];
  // How many entries show before "Show more".
  initialPageSize: number;
  // Entries only, for a summary on another page.
  compact?: boolean;
};

const LEVELS = ['info', 'warning', 'error'] as const;
const icons = {
  info: InformationCircleIcon,
  warning: Alert02Icon,
  error: AlertCircleIcon,
};
// Longer messages start clamped and can be opened.
const LONG = 150;

// Always with 24 hours, so that the times stand below each other.
const stamp = (time: string) =>
  formatMoment(time, {
    ...(!isToday(new Date(time)) && { month: 'short', day: 'numeric' }),
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  });

const Entry: FC<{ entry: LogEntry }> = ({ entry }) => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const { time, level, message } = entry;
  const long = message.length > LONG || message.includes('\n');
  const known = LEVELS.find(item => item === level);

  return (
    <li className={styles.entry} data-level={level}>
      <time className={styles.time} dateTime={time} title={formatExactly(time)}>
        {stamp(time)}
      </time>
      <span className={styles.level}>
        <Icon icon={icons[known ?? 'info']} size={15} />
        {known ? t(Localization.Admin.LogTable[known]) : level}
      </span>
      <div className={styles.message}>
        <div className={styles.text} data-clamped={(long && !open) || undefined}>
          <LinkedText>{message}</LinkedText>
        </div>
      </div>
      {long && (
        <button
          type="button"
          className={styles.expand}
          aria-expanded={open}
          aria-label={t(Localization.Admin.LogTable.showFull)}
          onClick={() => setOpen(!open)}
        >
          <Icon icon={ArrowDown01Icon} size={16} />
        </button>
      )}
    </li>
  );
};

export const LogTable: FC<LogTableProps> = ({ logs, initialPageSize, compact = false }) => {
  const { t } = useTranslation();
  const { LogTable: L } = Localization.Admin;
  const [level, setLevel] = useState('all');
  const [query, setQuery] = useState('');
  const [limit, setLimit] = useState(initialPageSize);

  const entries = useMemo(() => {
    // The same message can be logged twice in one instant, so repeats are numbered.
    const seen = new Map<string, number>();
    return [...((logs ?? []) as LogEntry[])]
      .sort((a, b) => new Date(b.time).getTime() - new Date(a.time).getTime())
      .map(entry => {
        const id = `${entry.time}${entry.level}${entry.message}`;
        const repeat = seen.get(id) ?? 0;
        seen.set(id, repeat + 1);
        return { ...entry, key: `${id}${repeat}` };
      });
  }, [logs]);
  const words = query.trim().toLowerCase();
  const searched = words
    ? entries.filter(entry => entry.message.toLowerCase().includes(words))
    : entries;
  const matching = level === 'all' ? searched : searched.filter(entry => entry.level === level);
  const visible = matching.slice(0, limit);
  const count = (name: string) =>
    name === 'all' ? searched.length : searched.filter(entry => entry.level === name).length;

  if (!entries.length) {
    return (
      <EmptyState icon={<Icon icon={ScrollIcon} size={20} />} title={t(L.empty)}>
        {t(L.emptyHint)}
      </EmptyState>
    );
  }

  const clear = () => {
    setLevel('all');
    setQuery('');
  };

  return (
    <div className="logs-section">
      {!compact && (
        <div className={styles.toolbar}>
          <SegmentedControl
            label={t(L.filterLabel)}
            value={level}
            onValueChange={setLevel}
            options={['all', ...LEVELS].map(name => ({
              value: name,
              label: t(L[name]),
              accessory: <span className={styles.count}>{count(name)}</span>,
            }))}
          />
          <Input
            className={styles.search}
            prefix={<Icon icon={Search01Icon} size={16} />}
            placeholder={t(L.search)}
            aria-label={t(L.search)}
            allowClear
            value={query}
            onChange={event => setQuery(event.target.value)}
          />
          <CopyButton
            className={styles.copy}
            label={t(L.copy)}
            disabled={!matching.length}
            value={matching
              .map(entry => `${entry.time} ${entry.level} ${entry.message}`)
              .join('\n')}
          />
        </div>
      )}
      {visible.length ? (
        <ol className={styles.entries} data-compact={compact || undefined}>
          {visible.map(entry => (
            <Entry key={entry.key} entry={entry} />
          ))}
        </ol>
      ) : (
        <EmptyState
          icon={<Icon icon={Search01Icon} size={20} />}
          title={t(L.noMatch)}
          action={<Button onClick={clear}>{t(L.clearFilters)}</Button>}
        >
          {t(L.noMatchHint)}
        </EmptyState>
      )}
      {!compact && matching.length > limit && (
        <div className={styles.more}>
          <Button onClick={() => setLimit(limit + initialPageSize)}>
            {t(L.showMore, { count: Math.min(initialPageSize, matching.length - limit) })}
          </Button>
        </div>
      )}
    </div>
  );
};
