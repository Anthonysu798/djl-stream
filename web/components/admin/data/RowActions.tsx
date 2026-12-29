import { FC, ReactNode } from 'react';
import { Button, Tooltip } from 'antd';
import type { ButtonProps } from 'antd';
import cn from 'classnames';
import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import styles from './RowActions.module.scss';

export type RowActionsProps = {
  // Keeps the actions in view, for a row whose state they explain.
  pinned?: boolean;
  children: ReactNode;
};

// Actions for one table row. They come forward when the row is pointed at or
// focused, and are always there on touch screens. Clicks stay in the cell, so
// a clickable row does not also open. Other keys pass: an open menu listens for
// arrows, Tab and Escape on the window.
export const RowActions: FC<RowActionsProps> = ({ pinned = false, children }) => (
  <div
    className={cn(styles.actions, pinned && styles.pinned)}
    onClick={event => event.stopPropagation()}
    onKeyDown={event => {
      if (event.key === 'Enter' || event.key === ' ') event.stopPropagation();
    }}
    role="presentation"
  >
    {children}
  </div>
);

export type RowActionProps = Omit<ButtonProps, 'icon' | 'children' | 'type'> & {
  icon: IconProps['icon'];
  label: string;
  // Whose row it is in, where the label does not say so.
  about?: string;
};

export const RowAction: FC<RowActionProps> = ({ icon, label, about, className, ...rest }) => (
  <Tooltip title={label} mouseEnterDelay={0.3}>
    <Button
      {...rest}
      type="text"
      className={cn(styles.action, className)}
      aria-label={about ? `${label}: ${about}` : label}
      icon={<Icon icon={icon} size={17} mirrors={icon === ArrowUpRight01Icon} />}
    />
  </Tooltip>
);
