import { FC, useId } from 'react';
import styles from './Sparkline.module.scss';

export type SparklineProps = {
  values: number[];
  color?: string;
  width?: number;
  height?: number;
};

// The shape of a figure's recent past, beside the figure itself. Decorative:
// the number it accompanies carries the meaning.
export const Sparkline: FC<SparklineProps> = ({
  values,
  color = 'var(--ui-text-2)',
  width = 96,
  height = 28,
}) => {
  const id = useId();
  if (values.length < 2) return null;

  const top = Math.max(...values);
  const bottom = Math.min(...values);
  const range = top - bottom || 1;
  const points = values.map((value, index) => [
    (index / (values.length - 1)) * width,
    height - 2 - ((value - bottom) / range) * (height - 4),
  ]);
  const line = points
    .map(([x, y], i) => `${i ? 'L' : 'M'}${x.toFixed(1)} ${y.toFixed(1)}`)
    .join('');

  return (
    <svg
      className={styles.sparkline}
      viewBox={`0 0 ${width} ${height}`}
      width={width}
      height={height}
      preserveAspectRatio="none"
      aria-hidden="true"
    >
      <linearGradient id={id} x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" style={{ stopColor: color, stopOpacity: 0.28 }} />
        <stop offset="100%" style={{ stopColor: color, stopOpacity: 0 }} />
      </linearGradient>
      <path d={`${line}L${width} ${height}L0 ${height}Z`} fill={`url(#${id})`} />
      <path
        d={line}
        fill="none"
        style={{ stroke: color }}
        strokeWidth="1.5"
        strokeLinejoin="round"
        vectorEffect="non-scaling-stroke"
      />
    </svg>
  );
};
