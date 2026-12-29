import { FC, ReactNode } from 'react';
import { Input } from 'antd';
import type { InputProps } from 'antd';
import { Search01Icon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import { formatNumber } from './formatWhen';
import styles from './Toolbar.module.scss';

// Search and filters above a table. Pushes `end` to the far side.
export const Toolbar: FC<{ children: ReactNode; end?: ReactNode }> = ({ children, end }) => (
  <div className={styles.toolbar}>
    {children}
    {end && <div className={styles.end}>{end}</div>}
  </div>
);

export type SearchFieldProps = Omit<InputProps, 'onChange' | 'value' | 'prefix'> & {
  value: string;
  onChange: (value: string) => void;
  label: string;
};

export const SearchField: FC<SearchFieldProps> = ({ value, onChange, label, ...rest }) => (
  <Input
    allowClear
    {...rest}
    className={styles.search}
    type="search"
    value={value}
    placeholder={label}
    aria-label={label}
    prefix={<Icon icon={Search01Icon} size={16} />}
    onChange={event => onChange(event.target.value)}
  />
);

// The figure beside a filter's name.
export const Count: FC<{ value: number; attention?: boolean }> = ({ value, attention = false }) => (
  <span className={styles.count} data-attention={attention || undefined}>
    {formatNumber(value)}
  </span>
);
