import { FC, useState } from 'react';
import { Button, message, Popconfirm } from 'antd';
import { useTranslation } from '../../../utils/useTranslation';
import { FeatureRequest } from '../../../hooks/useFeatureRequests';
import { Localization } from '../../../types/localization';
import { Peer } from '../data/Peer';
import { Panel } from '../ui/AdminPage';
import styles from './FederatedServers.module.scss';

export interface FeatureRequestsProps {
  requests: FeatureRequest[];
  onApprove: (actorIRI: string) => Promise<void>;
  onReject: (actorIRI: string) => Promise<void>;
}

const { FeaturedStreams: F } = Localization.Admin;

// Servers asking to show this stream on their page. Renders nothing when
// nobody is waiting for an answer.
export const FeatureRequests: FC<FeatureRequestsProps> = ({ requests, onApprove, onReject }) => {
  const { t } = useTranslation();
  const [pendingIRI, setPendingIRI] = useState<string | null>(null);

  if (requests.length === 0) return null;

  const handle = async (
    actorIRI: string,
    action: (iri: string) => Promise<void>,
    failKey: string,
  ) => {
    setPendingIRI(actorIRI);
    try {
      await action(actorIRI);
    } catch {
      message.error(t(failKey));
    } finally {
      setPendingIRI(null);
    }
  };

  return (
    <Panel flush title={t(F.featureRequestsTitle)} description={t(F.featureRequestsDescription)}>
      <ul className={styles.list}>
        {requests.map(({ link, name, username, image }) => (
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
                disabled={pendingIRI === link}
                onClick={() => handle(link, onReject, F.failedToReject)}
              >
                {t(F.rejectButton)}
              </Button>
              <Popconfirm
                title={t(F.approveConfirm, { name: name || username || link })}
                okText={t(F.confirmYes)}
                cancelText={t(F.confirmNo)}
                placement="topRight"
                onConfirm={() => handle(link, onApprove, F.failedToApprove)}
              >
                <Button type="primary" size="small" loading={pendingIRI === link}>
                  {t(F.approveButton)}
                </Button>
              </Popconfirm>
            </div>
          </li>
        ))}
      </ul>
    </Panel>
  );
};
