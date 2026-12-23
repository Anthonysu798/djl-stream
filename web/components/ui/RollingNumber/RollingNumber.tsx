import { FC } from 'react';
import { AnimatedCounter } from '../../arc/animated-counter/animated-counter';
import styles from './RollingNumber.module.scss';

export type RollingNumberProps = {
  value: number;
  decimals?: number;
  prefix?: string;
  suffix?: string;
  // Rolls up from zero the first time it is seen.
  animateOnView?: boolean;
};

// A live figure. Digits roll to their new value like an odometer, so a change
// in the audience is seen without the layout moving.
export const RollingNumber: FC<RollingNumberProps> = props => (
  <span className={styles.root}>
    <AnimatedCounter {...props} />
  </span>
);
