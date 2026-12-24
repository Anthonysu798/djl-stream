import { FC, ReactNode } from 'react';
import cn from 'classnames';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import styles from './ChatNotice.module.scss';

export type ChatNoticeProps = {
  icon: IconProps['icon'];
  // `raised` is for the rare notice meant for this viewer alone, `warning` when
  // it takes something away from them.
  tone?: 'quiet' | 'raised' | 'warning';
  className?: string;
  children: ReactNode;
};

// One line about the room, not something a person said: joins, name changes,
// role changes. Quieter than a message so the conversation stays in front.
export const ChatNotice: FC<ChatNoticeProps> = ({ icon, tone = 'quiet', className, children }) => (
  <div className={cn(styles.notice, styles[tone], className)}>
    <span className={styles.icon}>
      <Icon icon={icon} size={14} />
    </span>
    <span className={styles.text}>{children}</span>
  </div>
);
