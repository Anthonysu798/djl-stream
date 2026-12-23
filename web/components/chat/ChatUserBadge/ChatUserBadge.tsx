import React, { FC } from 'react';
import cn from 'classnames';
import { authorStyle } from '../useAuthorGround';
import styles from './ChatUserBadge.module.scss';

export type ChatUserBadgeProps = {
  badge: React.ReactNode;
  userColor: number;
  title: string;
};

export const ChatUserBadge: FC<ChatUserBadgeProps> = ({ badge, userColor, title }) => (
  <span
    style={authorStyle(userColor)}
    className={cn([styles.badge, 'chat-user-badge'])}
    title={title}
    role="img"
    aria-label={title}
  >
    {badge}
  </span>
);
