import { FC, ReactNode } from 'react';
import { RollingNumber } from '../../ui/RollingNumber/RollingNumber';
import styles from './Gauge.module.scss';

export type GaugeTone = 'ok' | 'warning' | 'error';

export type GaugeProps = {
  label: ReactNode;
  // 0 to 100, or undefined while nothing has been read.
  value?: number;
  // Where warning and error begin.
  warning: number;
  critical: number;
  status: ReactNode;
  children?: ReactNode;
};

export const gaugeTone = (value: number, warning: number, critical: number): GaugeTone => {
  if (value >= critical) return 'error';
  return value >= warning ? 'warning' : 'ok';
};

const SWEEP = 240;
const RADIUS = 52;
const CENTER = 64;

const point = (percent: number, radius: number) => {
  const angle = ((percent / 100) * SWEEP - SWEEP / 2 - 90) * (Math.PI / 180);
  return [CENTER + radius * Math.cos(angle), CENTER + radius * Math.sin(angle)];
};

const arc = (from: number, to: number, radius = RADIUS) => {
  const [x1, y1] = point(from, radius);
  const [x2, y2] = point(to, radius);
  const large = ((to - from) / 100) * SWEEP > 180 ? 1 : 0;
  const coordinates = [x1, y1, x2, y2].map(value => value.toFixed(2));
  return `M${coordinates[0]} ${coordinates[1]}A${radius} ${radius} 0 ${large} 1 ${coordinates[2]} ${coordinates[3]}`;
};

// A dial for something with a ceiling. The outer rim shows where trouble
// starts, so the reading makes sense without knowing the limits.
export const Gauge: FC<GaugeProps> = ({ label, value, warning, critical, status, children }) => {
  const known = value !== undefined && !Number.isNaN(value);
  const reading = known ? Math.min(100, Math.max(0, value)) : 0;

  return (
    <div className={styles.gauge} data-tone={known ? gaugeTone(value, warning, critical) : 'none'}>
      <div className={styles.dial}>
        <svg viewBox="0 0 128 104" aria-hidden="true">
          <path d={arc(0, 100)} className={styles.track} />
          <path d={arc(warning, critical, 61)} className={styles.zoneWarning} />
          <path d={arc(critical, 100, 61)} className={styles.zoneCritical} />
          <path
            d={arc(0, 100)}
            className={styles.value}
            pathLength={100}
            style={{ strokeDashoffset: 100 - reading }}
          />
        </svg>
        <div className={styles.number}>
          {known ? <RollingNumber value={Math.round(value)} suffix="%" /> : '-'}
        </div>
      </div>
      <div className={styles.words}>
        <div className={styles.label}>
          {label}
          {known && <span className={styles.status}>{status}</span>}
        </div>
        {children && <div className={styles.note}>{children}</div>}
      </div>
    </div>
  );
};
