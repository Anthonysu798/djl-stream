/*
Chart styling (reveal wipe, textured fills, dashed grid) adapted from Evil
Charts, https://evilcharts.com, MIT License, Copyright (c) 2026 Gurbinder.
See THIRD-PARTY-NOTICES.md.
*/
import { FC, useId, useMemo, useRef, useState } from 'react';
import cn from 'classnames';
import { addMonths, startOfDay, startOfMonth } from 'date-fns';
import { useAtomValue } from 'jotai';
import { motion, useReducedMotion } from 'motion/react';
import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { Button } from 'antd';
import { Download04Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../utils/i18n';
import { Localization } from '../../types/localization';
import { formatMoment, formatNumber } from '../admin/data/formatWhen';
import { textDirectionAtom } from '../theme/uiTheme';
import { Icon } from '../ui/Icon/Icon';
import { saveChartImage } from './saveChartImage';
import styles from './TimeSeriesChart.module.scss';

export type TimedValue = { time: string | number | Date; value: number };

export type ChartSeries = {
  name: string;
  data: TimedValue[];
  // Defaults to --ui-series-N by position. Series 1 is ember, for live audience
  // only; pass a color for anything else.
  color?: string;
  // Texture tells series apart without relying on hue.
  fill?: 'gradient' | 'hatched' | 'dotted' | 'none';
  dashed?: boolean;
};

export type TimeSeriesChartProps = {
  series: ChartSeries[];
  unit?: string;
  height?: number;
  logarithmic?: boolean;
  min?: number;
  // Lower is better: draws small values at the top.
  reversed?: boolean;
  // Names the file when the chart is saved. Omit to hide the control.
  downloadName?: string;
  formatValue?: (value: number) => string;
  className?: string;
  // The period to draw, when it is longer than what was recorded.
  period?: [number, number];
  // For samples taken at a steady pace: draws steps, and leaves a gap where
  // samples are missing rather than a line nobody measured.
  sampled?: boolean;
};

const HOUR = 3600 * 1000;

const axisFormat = (span: number): Intl.DateTimeFormatOptions => {
  if (span <= 36 * HOUR) return { hour: 'numeric', minute: '2-digit' };
  if (span <= 60 * 24 * HOUR) return { month: 'short', day: 'numeric' };
  return { month: 'short', year: 'numeric' };
};

const MINUTE = 60 * 1000;
const TICK_STEPS = [
  ...[1, 2, 5, 10, 15, 30].map(minutes => minutes * MINUTE),
  ...[1, 2, 3, 6, 12, 24, 48, 24 * 7, 24 * 14].map(hours => hours * HOUR),
];

// Marks the axis at even, round times. Left alone the chart marks the samples
// themselves, which bunch up wherever there happen to be some.
const evenTicks = (start: number, end: number) => {
  const step = TICK_STEPS.find(size => (end - start) / size <= 7);
  const ticks: number[] = [];
  if (step) {
    const midnight = startOfDay(start).getTime();
    const first = midnight + Math.ceil((start - midnight) / step) * step;
    for (let time = first; time <= end; time += step) ticks.push(time);
  } else {
    for (let time = addMonths(startOfMonth(start), 1); time.getTime() <= end;) {
      ticks.push(time.getTime());
      time = addMonths(time, 1);
    }
  }
  return ticks.length > 1 ? ticks : undefined;
};

// Joins every series on its timestamp so one crosshair reads them all.
const toRows = (series: ChartSeries[]) => {
  const rows = new Map<number, Record<string, number>>();
  series.forEach((item, index) => {
    (item.data ?? []).forEach(point => {
      const time = new Date(point.time).getTime();
      if (Number.isNaN(time)) return;
      const row = rows.get(time) ?? { time };
      row[`s${index}`] = point.value;
      rows.set(time, row);
    });
  });
  return [...rows.values()].sort((a, b) => a.time - b.time);
};

// Ends each run of samples where the next one is overdue.
const breakAtGaps = (rows: Record<string, number>[]) => {
  if (rows.length < 3) return rows;
  const steps = rows.slice(1).map((row, index) => row.time - rows[index].time);
  const usual = [...steps].sort((a, b) => a - b)[Math.floor(steps.length / 2)];
  return rows.flatMap((row, index) => {
    if (index === rows.length - 1 || steps[index] <= usual * 3) return [row];
    const end = row.time + usual;
    return [row, { ...row, time: end }, { time: end + 1 }];
  });
};

type TooltipBodyProps = {
  active?: boolean;
  label?: number;
  payload?: { dataKey?: string; value?: number }[];
  series: ChartSeries[];
  colorOf: (index: number) => string;
  formatValue: (value: number) => string;
  isMirrored: boolean;
};

const TooltipBody: FC<TooltipBodyProps> = ({
  active,
  label,
  payload,
  series,
  colorOf,
  formatValue,
  isMirrored,
}) => {
  if (!active || !payload?.length) return null;
  return (
    <div className={styles.tooltip} dir={isMirrored ? 'rtl' : 'ltr'}>
      <div className={styles.tooltipTime}>
        {formatMoment(label, {
          month: 'short',
          day: 'numeric',
          hour: 'numeric',
          minute: '2-digit',
        })}
      </div>
      {series.map((item, index) => {
        const entry = payload.find(p => p.dataKey === `s${index}`);
        if (entry?.value === undefined || entry.value === null) return null;
        return (
          <div key={item.name} className={styles.tooltipRow}>
            <span className={styles.key} style={{ background: colorOf(index) }} />
            <span className={styles.tooltipName}>{item.name}</span>
            <span className={styles.tooltipValue}>{formatValue(entry.value)}</span>
          </div>
        );
      })}
    </div>
  );
};

export const TimeSeriesChart: FC<TimeSeriesChartProps> = ({
  series,
  unit = '',
  height = 260,
  logarithmic = false,
  min,
  reversed = false,
  downloadName,
  formatValue,
  className,
  period,
  sampled = false,
}) => {
  const { t } = useTranslation();
  const id = useId().replace(/[^a-zA-Z0-9]/g, '');
  const reduced = useReducedMotion();
  const [focused, setFocused] = useState<number | null>(null);
  const container = useRef<HTMLDivElement>(null);

  const rows = useMemo(
    () => (sampled ? breakAtGaps(toRows(series)) : toRows(series)),
    [series, sampled],
  );
  // Counts, such as people, never need a gridline at half of one.
  const isCount = series.every(item => (item.data ?? []).every(p => Number.isInteger(p.value)));
  const highest = Math.max(1, ...series.flatMap(item => (item.data ?? []).map(p => p.value)));
  const [start, end] = period ?? [rows[0]?.time ?? 0, rows[rows.length - 1]?.time ?? 0];
  const ticks = useMemo(() => evenTicks(start, end), [start, end]);
  const tick = axisFormat(end - start);
  // Time runs the way the text does, like in DayChart.
  const isMirrored = useAtomValue(textDirectionAtom) === 'rtl';
  const colorOf = (index: number) => series[index].color ?? `var(--ui-series-${(index % 4) + 1})`;
  const readValue =
    formatValue ??
    ((value: number) =>
      `${formatNumber(value, { maximumFractionDigits: 1 })}${unit ? ` ${unit}` : ''}`);

  if (rows.length < 2) {
    return (
      <div className={cn(styles.empty, className)} style={{ height }}>
        {t(Localization.Admin.Chart.noData)}
      </div>
    );
  }

  const emphasis = (index: number) => (focused === null || focused === index ? 1 : 0.18);

  return (
    <div className={cn(styles.chart, className)} ref={container}>
      {(series.length > 1 || downloadName) && (
        <div className={styles.toolbar}>
          <ul className={styles.legend}>
            {series.length > 1 &&
              series.map((item, index) => (
                <li key={item.name}>
                  <button
                    type="button"
                    className={styles.legendItem}
                    aria-pressed={focused === index}
                    onClick={() => setFocused(focused === index ? null : index)}
                  >
                    <span className={styles.key} style={{ background: colorOf(index) }} />
                    {item.name}
                  </button>
                </li>
              ))}
          </ul>
          {downloadName && (
            <Button
              type="text"
              size="small"
              icon={<Icon icon={Download04Icon} size={16} />}
              aria-label={t(Localization.Admin.Chart.download)}
              title={t(Localization.Admin.Chart.download)}
              onClick={() => saveChartImage(container.current, downloadName)}
            />
          )}
        </div>
      )}
      {/* The numbers at the axes would move to the other side of their marks. */}
      <div dir="ltr">
        <ResponsiveContainer width="100%" height={height}>
          <ComposedChart
            data={rows}
            margin={{ top: 8, right: isMirrored ? 0 : 8, bottom: 0, left: isMirrored ? 8 : 0 }}
          >
            <defs>
              <mask
                id={`${id}-reveal`}
                maskUnits="userSpaceOnUse"
                maskContentUnits="userSpaceOnUse"
                x="0"
                y="0"
                width="100%"
                height="100%"
              >
                <motion.rect
                  initial={reduced ? false : { scaleX: 0 }}
                  animate={{ scaleX: 1 }}
                  transition={{ duration: 0.9, ease: [0.22, 1, 0.36, 1] }}
                  style={{ originX: isMirrored ? 1 : 0 }}
                  width="100%"
                  height="100%"
                  fill="white"
                />
              </mask>
              <linearGradient id={`${id}-fade`} x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stopColor="white" stopOpacity={0.34} />
                <stop offset="100%" stopColor="white" stopOpacity={0} />
              </linearGradient>
              <pattern
                id={`${id}-hatch`}
                width="6"
                height="6"
                patternUnits="userSpaceOnUse"
                patternTransform="rotate(-45)"
              >
                <rect width="1.5" height="6" fill="white" fillOpacity="0.5" />
              </pattern>
              <pattern id={`${id}-dots`} width="7" height="7" patternUnits="userSpaceOnUse">
                <circle cx="3.5" cy="3.5" r="1" fill="white" fillOpacity="0.6" />
              </pattern>
              {series.map((item, index) => {
                const texture = { hatched: 'hatch', dotted: 'dots' }[item.fill ?? ''];
                return (
                  // eslint-disable-next-line react/no-array-index-key
                  <g key={index}>
                    <mask id={`${id}-m${index}`}>
                      <rect width="100%" height="100%" fill={`url(#${id}-fade)`} />
                      {texture && (
                        <rect
                          width="100%"
                          height="100%"
                          fill={`url(#${id}-${texture})`}
                          opacity="0.7"
                        />
                      )}
                    </mask>
                    <pattern
                      id={`${id}-f${index}`}
                      width="100%"
                      height="100%"
                      patternUnits="userSpaceOnUse"
                    >
                      <rect
                        width="100%"
                        height="100%"
                        style={{ fill: colorOf(index) }}
                        mask={`url(#${id}-m${index})`}
                      />
                    </pattern>
                  </g>
                );
              })}
            </defs>
            <CartesianGrid vertical={false} strokeDasharray="3 5" stroke="var(--ui-line-strong)" />
            <XAxis
              dataKey="time"
              type="number"
              reversed={isMirrored}
              scale="time"
              domain={period ?? ['dataMin', 'dataMax']}
              ticks={ticks}
              tickFormatter={value => formatMoment(value, tick)}
              tickLine={false}
              axisLine={false}
              minTickGap={48}
              tickMargin={10}
              tick={{ fill: 'var(--ui-text-3)', fontSize: 12 }}
            />
            <YAxis
              width={48}
              orientation={isMirrored ? 'right' : 'left'}
              scale={logarithmic ? 'log' : 'auto'}
              domain={[min ?? (logarithmic ? 'auto' : 0), 'auto']}
              allowDataOverflow={logarithmic}
              reversed={reversed}
              tickFormatter={value =>
                formatNumber(value, { notation: 'compact', maximumFractionDigits: 1 })
              }
              tickLine={false}
              axisLine={false}
              tickCount={isCount ? Math.min(5, highest + 1) : 5}
              allowDecimals={!isCount}
              tick={{ fill: 'var(--ui-text-3)', fontSize: 12 }}
            />
            <Tooltip
              isAnimationActive={!reduced}
              animationDuration={140}
              cursor={{ stroke: 'var(--ui-text-3)', strokeDasharray: '3 4' }}
              content={
                <TooltipBody
                  series={series}
                  colorOf={colorOf}
                  formatValue={readValue}
                  isMirrored={isMirrored}
                />
              }
            />
            {series.map((item, index) => {
              const shared = {
                dataKey: `s${index}`,
                name: item.name,
                type: sampled ? ('stepAfter' as const) : ('monotone' as const),
                stroke: colorOf(index),
                strokeWidth: 2,
                strokeDasharray: item.dashed ? '5 5' : undefined,
                strokeOpacity: emphasis(index),
                connectNulls: !sampled,
                isAnimationActive: false,
                dot: false as const,
                activeDot: { r: 4, strokeWidth: 2, stroke: 'var(--ui-surface)' },
                mask: `url(#${id}-reveal)`,
              };
              return item.fill === 'none' ? (
                <Line key={item.name} {...shared} />
              ) : (
                <Area
                  key={item.name}
                  {...shared}
                  fill={`url(#${id}-f${index})`}
                  fillOpacity={emphasis(index)}
                />
              );
            })}
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};
