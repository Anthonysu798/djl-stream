import { ButtonHTMLAttributes, forwardRef } from 'react';
import { MenuProps } from 'antd';
import { MoreHorizontalIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ChatModerationActionMenu.module.scss';

export type MessageMenuButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  // Whose message it is about.
  name: string;
};

// For the `onClick` of the menu. Choosing an item gives the focus back to the button,
// and the same press of Enter would open the menu again.
export const keepEnter: MenuProps['onClick'] = ({ domEvent }) => domEvent.preventDefault();

// The dots that open the menu of a moderator on a message.
export const MessageMenuButton = forwardRef<HTMLButtonElement, MessageMenuButtonProps>(
  ({ name, className, ...props }, ref) => {
    const { t } = useTranslation();
    return (
      <button
        // The menu passes on what opens it.
        // eslint-disable-next-line react/jsx-props-no-spreading
        {...props}
        ref={ref}
        type="button"
        className={`${styles.trigger} ${className ?? ''}`}
        aria-label={t(Localization.Frontend.Moderation.menuLabel, { name })}
        aria-haspopup="menu"
      >
        <Icon icon={MoreHorizontalIcon} size={16} />
      </button>
    );
  },
);
