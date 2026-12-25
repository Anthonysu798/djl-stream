import { FC, ReactNode } from 'react';
import { Alert02Icon, InformationCircleIcon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import styles from './Notice.module.scss';

export type NoticeProps = {
  title: ReactNode;
  tone?: 'warning' | 'neutral';
  // One way on: a link or a button.
  action?: ReactNode;
  children?: ReactNode;
};

// Something the creator has to know before going on.
export const Notice: FC<NoticeProps> = ({ title, tone = 'warning', action, children }) => (
  <div className={styles.notice} data-tone={tone} role="status">
    <Icon icon={tone === 'warning' ? Alert02Icon : InformationCircleIcon} size={20} />
    <div className={styles.text}>
      <strong>{title}</strong>
      {children && <p>{children}</p>}
    </div>
    {action}
  </div>
);
