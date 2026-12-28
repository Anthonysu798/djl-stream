import { useState, ReactNode, FC } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { User, UserConnectionInfo } from '../../types/chat';
import { Localization } from '../../types/localization';
import { nameOf, otherUsernameOf } from './data/nameOf';
import { UserAvatar } from './data/UserAvatar';
import { UserDetailsModal } from './UserDetailsModal';
import styles from './UserPopover.module.scss';

export type UserPopoverProps = {
  user: User;
  connectionInfo?: UserConnectionInfo | null;
  // The name, or whatever else should open the details.
  children: ReactNode;
  // Called after the user was banned, unbanned or given another role.
  onChanged?: () => void;
};

// A user's avatar and name. Opens everything known about them.
export const UserPopover: FC<UserPopoverProps> = ({
  user,
  connectionInfo = null,
  children,
  onChanged,
}) => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);

  return (
    <>
      <button
        type="button"
        title={t(Localization.Admin.Users.openDetails, { name: nameOf(user) })}
        className={styles.trigger}
        onClick={() => setOpen(true)}
      >
        <UserAvatar name={user.displayName} color={user.displayColor} />
        <span className={styles.name}>
          {children}
          {otherUsernameOf(user) && (
            <span className={styles.username}>{otherUsernameOf(user)}</span>
          )}
        </span>
      </button>
      <UserDetailsModal
        user={user}
        connectionInfo={connectionInfo}
        open={open}
        onClose={() => setOpen(false)}
        onChanged={onChanged}
      />
    </>
  );
};
