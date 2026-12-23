import { FC, ReactNode } from 'react';
import cn from 'classnames';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import styles from './Pill.module.scss';

export type PillProps = {
  tone?: 'ok' | 'warning' | 'error' | 'neutral';
  icon?: IconProps['icon'];
  title?: string;
  className?: string;
  children: ReactNode;
};

// A short label on a row: a role, a state, a category.
export const Pill: FC<PillProps> = ({ tone = 'neutral', icon, title, className, children }) => (
  <span className={cn(styles.pill, className)} data-tone={tone} title={title}>
    {icon && <Icon icon={icon} size={13} />}
    {children}
  </span>
);

export const PillGroup: FC<{ children: ReactNode }> = ({ children }) => (
  <span className={styles.group}>{children}</span>
);
