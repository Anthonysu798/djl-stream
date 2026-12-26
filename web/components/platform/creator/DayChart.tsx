import { FC, KeyboardEvent, PointerEvent, useId, useState } from 'react';
import cn from 'classnames';
import { DayCount } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useNumbers } from '../useNumbers';
import { useFormats } from './useFormats';
import styles from './DayChart.module.scss';

const { Creator } = Localization.Platform;

export type DayChartProps = {
  // What is counted.
  label: string;
  days: DayCount[];
  // Live audience is ember. Everything else has another color.
  tone: 'audience' | 'followers';
  className?: string;
};

// The end of the scale: a round number not far above the highest one, and even,
// so that there is a whole number halfway.
export const scaleEnd = (highest: number): number => {
  if (highest <= 2) return 2;
  const power = 10 ** Math.floor(Math.log10(highest));
  const size = [1, 1.2, 1.6, 2, 4, 6, 8, 10].find(factor => factor * power >= highest);
  return Math.round(size * power);
};

const LABELS = 6;
// With as many labels or more, a narrow chart leaves out every second.
const MANY_LABELS = 5;
// From here on the last column is too close to the end to center a date under it.
const MANY_DAYS = 15;

// A number for each day, as columns: a day without a stream has none, where a
// line would draw one that nobody measured. The columns run the way the text
// does, and the same numbers are there as a table for screen readers.
export const DayChart: FC<DayChartProps> = ({ label, days, tone, className }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();
  const hintId = useId();
  const [active, setActive] = useState<number | null>(null);

  const end = scaleEnd(Math.max(0, ...days.map(({ count }) => count)));
  const every = Math.ceil(days.length / LABELS);
  // Counted from the end, because the last day is the one people look for.
  const labels = days
    .map(({ day }, index) => ({ day, index, fromEnd: (days.length - 1 - index) / every }))
    .filter(({ fromEnd }) => Number.isInteger(fromEnd));
  const shown = active === null ? undefined : days[active];

  const isMirrored = (element: Element) => getComputedStyle(element).direction === 'rtl';

  const onPointer = (event: PointerEvent<HTMLDivElement>) => {
    const { left, right, width } = event.currentTarget.getBoundingClientRect();
    const passed = isMirrored(event.currentTarget) ? right - event.clientX : event.clientX - left;
    const index = Math.floor((passed / width) * days.length);
    setActive(Math.min(days.length - 1, Math.max(0, index)));
  };

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const last = days.length - 1;
    const isForward = event.key === (isMirrored(event.currentTarget) ? 'ArrowLeft' : 'ArrowRight');
    if (isForward) setActive(before => (before === null ? 0 : Math.min(last, before + 1)));
    else if (/^Arrow(Left|Right)$/.test(event.key)) {
      setActive(before => (before === null ? last : Math.max(0, before - 1)));
    } else if (event.key === 'Home') setActive(0);
    else if (event.key === 'End') setActive(last);
    else if (event.key === 'Escape' && active !== null) setActive(null);
    else return;
    event.preventDefault();
  };

  return (
    <figure className={cn(styles.chart, className)} data-tone={tone}>
      <div className={styles.plot}>
        <div className={styles.scale} aria-hidden="true">
          {[end, end / 2, 0].map(value => (
            <span key={value}>{numbers.short(value)}</span>
          ))}
        </div>
        <div
          className={styles.columns}
          // Keyboards go through the days, so the plot has to take the focus.
          // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
          tabIndex={0}
          role="group"
          aria-label={label}
          aria-describedby={hintId}
          onPointerMove={onPointer}
          onPointerDown={onPointer}
          // A finger leaves as soon as it is lifted, and then somebody wants to read.
          onPointerLeave={event => event.pointerType !== 'touch' && setActive(null)}
          onPointerCancel={() => setActive(null)}
          onBlur={() => setActive(null)}
          onKeyDown={onKeyDown}
        >
          {days.map(({ day, count }, index) => (
            <span
              key={day}
              className={styles.day}
              data-active={index === active || undefined}
              aria-hidden="true"
            >
              <span
                className={styles.column}
                data-empty={count === 0 || undefined}
                style={{ blockSize: `${(count / end) * 100}%` }}
              />
            </span>
          ))}
          {/* Always there, because screen readers only read out what changes in it. */}
          <div
            role="status"
            className={shown && styles.tooltip}
            // Beside its column, on the side that has more room.
            style={
              active < days.length / 2
                ? { insetInlineStart: `calc(${((active + 1) / days.length) * 100}% + 0.375rem)` }
                : { insetInlineEnd: `calc(${(1 - active / days.length) * 100}% + 0.375rem)` }
            }
          >
            {shown && (
              <>
                <strong>{numbers.exact(shown.count)}</strong> <span>{formats.day(shown.day)}</span>
              </>
            )}
          </div>
        </div>
        <div className={styles.axis} aria-hidden="true">
          {labels.map(({ day, index, fromEnd }) => {
            const isAtEnd = fromEnd === 0 && days.length >= MANY_DAYS;
            return (
              <span
                key={day}
                data-minor={(labels.length >= MANY_LABELS && fromEnd % 2 === 1) || undefined}
                data-centered={!isAtEnd || undefined}
                style={
                  isAtEnd
                    ? { insetInlineEnd: 0 }
                    : { insetInlineStart: `${((index + 0.5) / days.length) * 100}%` }
                }
              >
                {formats.day(day)}
              </span>
            );
          })}
        </div>
      </div>
      <p id={hintId} className="visually-hidden">
        {t(Creator.utcDays)}
      </p>
      <table className="visually-hidden">
        <caption>{label}</caption>
        <thead>
          <tr>
            <th scope="col">{t(Creator.day)}</th>
            <th scope="col">{label}</th>
          </tr>
        </thead>
        <tbody>
          {days.map(({ day, count }) => (
            <tr key={day}>
              <th scope="row">{formats.day(day)}</th>
              <td>{numbers.exact(count)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </figure>
  );
};
