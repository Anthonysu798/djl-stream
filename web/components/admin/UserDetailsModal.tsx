import { FC, ReactNode } from 'react';
import { Modal } from 'antd';
import { format, formatDistanceToNow } from 'date-fns';
import { uniq } from 'lodash';
import { useTranslation } from '../../utils/useTranslation';
import { User, UserConnectionInfo } from '../../types/chat';
import { Localization } from '../../types/localization';
import { useClockSkew } from '../../utils/serverClock';
import { formatUAstring } from '../../utils/format';
import { TimeoutControl } from '../chat/TimeoutControl/TimeoutControl';
import { BanUserButton } from './BanUserButton';
import { UserAvatar } from './data/UserAvatar';
import { UserPills } from './data/UserPills';
import { useUserActions } from './data/useUserActions';
import { ModeratorUserButton } from './ModeratorUserButton';
import styles from './UserDetailsModal.module.scss';

export type UserDetailsModalProps = {
  user: User;
  open: boolean;
  onClose: () => void;
  connectionInfo?: UserConnectionInfo | null;
  // Called after a ban, a timeout or a role change, once the dialog has closed.
  onChanged?: () => void;
};

const { Users } = Localization.Admin;

// Everything known about one user, with the actions a moderator needs.
export const UserDetailsModal: FC<UserDetailsModalProps> = ({
  user,
  open,
  onClose,
  connectionInfo = null,
  onChanged,
}) => {
  const { t } = useTranslation();
  const { displayName, displayColor, createdAt, previousNames, nameChangedAt } = user;
  const { account, disabledAt, disabledReason } = user;
  const { connectedAt, messageCount, userAgent } = connectionInfo || {};

  const otherNames = uniq(previousNames ?? []).filter(name => name !== displayName);
  const renamed = previousNames?.length > 1 && nameChangedAt;

  const facts: [string, ReactNode][] = [
    ...(account
      ? ([[t(Localization.Platform.Operator.account), account.username]] as [string, ReactNode][])
      : []),
    [t(Users.joined), format(new Date(createdAt), 'PP p')],
    ...(connectionInfo
      ? ([
          [t(Users.connectedFor), formatDistanceToNow(new Date(connectedAt))],
          [t(Users.messagesSent), messageCount.toLocaleString()],
          [t(Users.browser), formatUAstring(userAgent)],
        ] as [string, ReactNode][])
      : []),
    ...(otherNames.length > 0
      ? ([
          [
            t(Users.previousNames),
            <span key="names" className={styles.names}>
              {otherNames.reverse().map(name => (
                <span key={name}>{name}</span>
              ))}
            </span>,
          ],
        ] as [string, ReactNode][])
      : []),
    ...(renamed
      ? ([
          [
            t(Users.renamed),
            t(Users.ago, { duration: formatDistanceToNow(new Date(nameChangedAt)) }),
          ],
        ] as [string, ReactNode][])
      : []),
    ...(disabledAt
      ? ([[t(Users.bannedOn), format(new Date(disabledAt), 'PP p')]] as [string, ReactNode][])
      : []),
    ...(disabledAt && disabledReason
      ? ([[t(Users.banReason), disabledReason]] as [string, ReactNode][])
      : []),
  ];

  const { timeOut } = useUserActions(user);
  const clockSkew = useClockSkew(open && !!user.timeoutUntil);
  const canBeTimedOut = !user.isBot && !disabledAt;

  const changed = () => {
    onClose();
    onChanged?.();
  };

  return (
    <Modal
      destroyOnHidden
      centered
      width={480}
      open={open}
      onCancel={onClose}
      title={
        <span className={styles.head}>
          <UserAvatar name={displayName} color={displayColor} size="lg" />
          <span className={styles.who}>
            <span className={styles.name}>{displayName}</span>
            <UserPills user={user} showAuth />
          </span>
        </span>
      }
      footer={
        <div className={styles.actions}>
          <ModeratorUserButton user={user} onClick={changed} />
          <BanUserButton user={user} isEnabled={!disabledAt} onClick={changed} />
        </div>
      }
    >
      <dl className={styles.facts}>
        {facts.map(([label, value]) => (
          <div key={label} className={styles.fact}>
            <dt>{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {canBeTimedOut && (
        <TimeoutControl
          timeoutUntil={user.timeoutUntil}
          clockSkew={clockSkew}
          onChange={async minutes => {
            if (await timeOut(minutes)) changed();
          }}
        />
      )}
    </Modal>
  );
};
