import { FC } from 'react';
import cn from 'classnames';
import styles from './DotField.module.scss';

export type DotFieldProps = {
  // Where the field is brightest.
  origin?: 'top' | 'center';
  className?: string;
};

// A quiet dotted ground that fades out from one point. Place it as the first
// child of a positioned element; it fills that element and ignores the pointer.
export const DotField: FC<DotFieldProps> = ({ origin = 'top', className }) => (
  <div className={cn(styles.field, styles[origin], className)} aria-hidden="true" />
);
