/* eslint-disable react/no-danger */

import { FC, useEffect, useState } from 'react';
import Head from 'next/head';
import dynamic from 'next/dynamic';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import styles from './OfflineEmbed.module.scss';
import { Modal } from '../Modal/Modal';
import { DotField } from '../DotField/DotField';
import { LiveBadge } from '../LiveBadge/LiveBadge';
import { Translation } from '../Translation/Translation';
import { Localization } from '../../../types/localization';

// The follow form is antd v6 (the first surface migrated off v4); theming
// comes from the app-wide AntdProvider in pages/_app.tsx. Load the form
// lazily so its chunk is only fetched when someone opens the follow modal.
const FollowForm = dynamic(
  () => import('../../modals/FollowModal/FollowForm').then(mod => mod.FollowForm),
  { ssr: false },
);

export type OfflineEmbedProps = {
  streamName: string;
  subtitle?: string;
  image: string;
  supportsFollows: boolean;
};

enum EmbedMode {
  CannotFollow = 1,
  CanFollow,
}

export const OfflineEmbed: FC<OfflineEmbedProps> = ({
  streamName,
  subtitle,
  image,
  supportsFollows,
}) => {
  const { t } = useTranslation();
  const [currentMode, setCurrentMode] = useState(EmbedMode.CanFollow);
  const [showFollowModal, setShowFollowModal] = useState(false);

  useEffect(() => {
    if (!supportsFollows) {
      setCurrentMode(EmbedMode.CannotFollow);
    } else if (currentMode === EmbedMode.CannotFollow) {
      setCurrentMode(EmbedMode.CanFollow);
    }
  }, [supportsFollows]);

  const followButtonPressed = async () => {
    setShowFollowModal(true);
  };

  return (
    <div>
      <Head>
        <title>{streamName}</title>
      </Head>
      <div className={styles.offlineContainer}>
        <DotField origin="center" />
        <div className={styles.content}>
          <div className={styles.identity}>
            <img className={styles.logo} src={image} alt="" />
            <h1 className={styles.streamName}>{streamName}</h1>
            <LiveBadge online={false} />
          </div>

          <h2 className={styles.offlineTitle}>
            <Translation
              translationKey={Localization.Frontend.OfflineEmbed.notLive}
              defaultText="This stream is not currently live."
            />
          </h2>
          <div className={styles.message} dangerouslySetInnerHTML={{ __html: subtitle }} />

          {currentMode === EmbedMode.CanFollow && (
            <>
              <Button className={styles.followButton} type="primary" onClick={followButtonPressed}>
                {t(Localization.Frontend.OfflineEmbed.followServer)}
              </Button>
              <Modal
                title={t(Localization.Frontend.OfflineEmbed.followTitle, { name: streamName })}
                open={showFollowModal}
                handleCancel={() => setShowFollowModal(false)}
              >
                <FollowForm />
              </Modal>
            </>
          )}
        </div>
      </div>
    </div>
  );
};
