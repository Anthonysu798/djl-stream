import { FC } from 'react';
import { ChannelPage } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useFormats } from '../creator/useFormats';
import styles from './OfflineStage.module.scss';

const { Channel } = Localization.Platform;

export type OfflineStageProps = {
  page: ChannelPage;
};

// In place of the video: when the channel was live last, and how not to miss it
// next time.
export const OfflineStage: FC<OfflineStageProps> = ({ page }) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const { channel, viewer, bannerUrl } = page;
  const { lastLiveAt } = channel;
  // The other two speak of a next time, which needs a first.
  const advice =
    (viewer.isOwner && Channel.offlineOwn) ||
    (lastLiveAt && (viewer.isFollowing ? Channel.offlineFollowed : Channel.offlineFollow));

  return (
    <section className={styles.stage}>
      {bannerUrl && <img src={bannerUrl} alt="" className={styles.banner} />}
      <div className={styles.words}>
        <h2>{t(Channel.offlineTitle, { name: channel.name })}</h2>
        <p>
          {lastLiveAt
            ? t(Channel.lastLive, { time: formats.ago(lastLiveAt) })
            : t(Channel.neverLive)}{' '}
          {advice && t(advice)}
        </p>
      </div>
    </section>
  );
};
