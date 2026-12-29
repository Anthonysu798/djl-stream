import { ButtonHTMLAttributes, createContext, forwardRef, useContext } from 'react';
import { MenuProps } from 'antd';
import { MoreHorizontalIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ChatModerationActionMenu.module.scss';

// The only message whose menu the Tab key stops at, or null for all of them. The way
// from the top of the chat to its field would have a stop for each message.
export const MenuStopContext = createContext<string | null>(null);

export type MessageMenuButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  // Whose message it is about.
  name: string;
  messageId?: string;
  // For people who don't moderate the chat, and can only report something.
  isViewer?: boolean;
};

// For the `onClick` of the menu. Choosing an item gives the focus back to the button,
// and the same press of Enter would open the menu again.
export const keepEnter: MenuProps['onClick'] = ({ domEvent }) => domEvent.preventDefault();

// For the `id` of the menu. Without one, a second menu looks for its items in the
// first, and the focus is lost when it opens.
export const menuId = (messageId: string) => `message-${messageId}`;

// The dots that open the menu of a message.
export const MessageMenuButton = forwardRef<HTMLButtonElement, MessageMenuButtonProps>(
  ({ name, messageId, isViewer = false, className, ...props }, ref) => {
    const { t } = useTranslation();
    const menuStop = useContext(MenuStopContext);
    const isStop = !messageId || menuStop === null || menuStop === messageId;
    return (
      <button
        // The menu passes on what opens it.
        // eslint-disable-next-line react/jsx-props-no-spreading
        {...props}
        ref={ref}
        type="button"
        tabIndex={isStop ? undefined : -1}
        className={`${styles.trigger} ${className ?? ''}`}
        aria-label={t(
          isViewer
            ? Localization.Platform.Channel.messageMenu
            : Localization.Frontend.Moderation.menuLabel,
          { name },
        )}
        aria-haspopup="menu"
      >
        <Icon icon={MoreHorizontalIcon} size={16} />
      </button>
    );
  },
);
