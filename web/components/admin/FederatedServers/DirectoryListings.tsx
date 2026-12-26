import { FC, useState } from 'react';
import { Button, message, Popconfirm } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { GlobeIcon } from '@hugeicons/core-free-icons';
import { DirectoryFollower } from '../../../hooks/useDirectoryFollowers';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { Peer } from '../data/Peer';
import { EmptyState, Panel } from '../ui/AdminPage';
import styles from './FederatedServers.module.scss';

export interface DirectoryListingsProps {
  directories: DirectoryFollower[];
  loading?: boolean;
  onRemove: (actorIRI: string) => Promise<void>;
  onResendApproval: (actorIRI: string) => Promise<void>;
}

const { FeaturedStreams: F } = Localization.Admin;

// The servers that show this stream now, with the way out of each.
export const DirectoryListings: FC<DirectoryListingsProps> = ({
  directories,
  loading = false,
  onRemove,
  onResendApproval,
}) => {
  const { t } = useTranslation();
  const [pendingAction, setPendingAction] = useState<string | null>(null);

  const handleRemove = async (actorIRI: string) => {
    setPendingAction(`remove:${actorIRI}`);
    try {
      await onRemove(actorIRI);
    } catch {
      message.error(t(F.failedToRemoveDirectory));
    } finally {
      setPendingAction(null);
    }
  };

  const handleResendApproval = async (actorIRI: string) => {
    setPendingAction(`resend:${actorIRI}`);
    try {
      await onResendApproval(actorIRI);
      message.success(t(F.approvalResent));
    } catch {
      message.error(t(F.failedToResendApproval));
    } finally {
      setPendingAction(null);
    }
  };

  return (
    <Panel
      flush
      title={t(F.directoryListingsTitle)}
      description={directories.length > 0 ? t(F.directoryListingsDescription) : undefined}
    >
      {!loading && directories.length === 0 && (
        <EmptyState icon={<Icon icon={GlobeIcon} size={20} />} title={t(F.directoryListingsEmpty)}>
          {t(F.directoryListingsEmptyHint)}
        </EmptyState>
      )}
      <ul className={styles.list} aria-busy={loading || undefined}>
        {directories.map(({ link, name, username, image }) => (
          <li key={link} className={styles.item}>
            <Peer
              name={name || username || link}
              href={link}
              image={image}
              detail={username || link}
            />
            <div className={styles.actions}>
              <Button
                size="small"
                loading={pendingAction === `resend:${link}`}
                disabled={pendingAction === `remove:${link}`}
                onClick={() => handleResendApproval(link)}
              >
                {t(F.resendApprovalButton)}
              </Button>
              <Popconfirm
                title={t(F.removeFromDirectoryConfirm)}
                okText={t(F.confirmYes)}
                cancelText={t(F.confirmNo)}
                placement="topRight"
                onConfirm={() => handleRemove(link)}
              >
                <Button
                  danger
                  size="small"
                  loading={pendingAction === `remove:${link}`}
                  disabled={pendingAction === `resend:${link}`}
                >
                  {t(F.removeFromDirectoryButton)}
                </Button>
              </Popconfirm>
            </div>
          </li>
        ))}
      </ul>
    </Panel>
  );
};
