import { FC } from 'react';
import { Tabs, TabsProps } from 'antd';
import cn from 'classnames';
import styles from './AdminTabs.module.scss';

// Sections of one settings page, with a pill that slides to the active one.
export const AdminTabs: FC<TabsProps> = ({ className, ...props }) => (
  <Tabs {...props} className={cn(styles.tabs, className)} />
);
