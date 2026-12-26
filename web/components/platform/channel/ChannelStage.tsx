import { FC, ReactNode, useCallback, useEffect, useState } from 'react';
import dynamic from 'next/dynamic';
import { ChannelPage } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { AutoplaySetting } from '../../../utils/autoplay';
import { getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { useTranslation } from '../../../utils/useTranslation';
import type { Playback } from '../../video/StreamPlayer/StreamPlayer';
import { Button } from '../Button/Button';
import { Loader } from '../../ui/Loader/Loader';
import styles from './ChannelStage.module.scss';

const { Channel, Shell } = Localization.Platform;

const StreamPlayer = dynamic(
  () => import('../../video/StreamPlayer/StreamPlayer').then(mod => mod.StreamPlayer),
  { ssr: false, loading: () => <div className={styles.screen} /> },
);

const ADULT_KEY = 'djl-adult';

const NOTHING: Playback = { playing: false, audible: false };

export type ChannelStageProps = {
  page: ChannelPage;
  // What takes the place of the video while there is none.
  offline: ReactNode;
  onPlayback: (playback: Playback) => void;
  onStalled: (stalled: boolean) => void;
  initiallyMuted?: boolean;
  autoplay?: AutoplaySetting;
  // Within the page of another website there is nowhere else to go.
  isEmbed?: boolean;
};

// The video of a channel, and what stands in its way.
export const ChannelStage: FC<ChannelStageProps> = ({
  page,
  offline,
  onPlayback,
  onStalled,
  initiallyMuted,
  autoplay = AutoplaySetting.Always,
  isEmbed = false,
}) => {
  const { t } = useTranslation();
  const { channel, viewer, playbackUrl, reconnecting } = page;
  const { name, title, mature, isLive, thumbnailUrl } = channel;
  const [isAdult, setIsAdult] = useState(() => getLocalStorage(ADULT_KEY) === '1');
  const [isPlaying, setIsPlaying] = useState(false);
  // The last seconds still play when the channel is not live anymore, and its
  // address is gone.
  const [source, setSource] = useState(playbackUrl);
  if (playbackUrl && playbackUrl !== source) setSource(playbackUrl);

  const report = useCallback(
    (playback: Playback) => {
      setIsPlaying(playback.playing);
      onPlayback(playback);
    },
    [onPlayback],
  );

  const isGated = mature && !isAdult && !viewer.isOwner;
  const hasVideo = !!source && (isLive || isPlaying) && !isGated;

  // A player that is taken away does not say goodbye.
  useEffect(() => {
    if (hasVideo) return;
    report(NOTHING);
    onStalled(false);
  }, [hasVideo, report, onStalled]);

  if (!isLive && !hasVideo) return offline;

  if (isGated) {
    return (
      <section className={styles.screen}>
        <div className={styles.gate}>
          <h2>{t(Channel.matureTitle)}</h2>
          <p>{t(Channel.matureText, { name })}</p>
          <div className={styles.choices}>
            <Button
              onClick={() => {
                setLocalStorage(ADULT_KEY, '1');
                setIsAdult(true);
              }}
            >
              {t(Channel.matureShow)}
            </Button>
            {!isEmbed && (
              <Button variant="quiet" href="/browse">
                {t(Shell.browse)}
              </Button>
            )}
          </div>
        </div>
      </section>
    );
  }

  if (!hasVideo) {
    return (
      <div className={styles.screen}>
        <Loader>{t(Localization.Frontend.Page.connecting)}</Loader>
      </div>
    );
  }

  // The player brings the same picture, but it takes a moment to load.
  const poster = !isPlaying && thumbnailUrl;

  return (
    <div
      className={styles.player}
      style={poster ? { backgroundImage: `url(${JSON.stringify(poster)})` } : undefined}
    >
      <StreamPlayer
        source={source}
        online
        title={title || name}
        thumbnailUrl={thumbnailUrl}
        autoplay={autoplay}
        initiallyMuted={initiallyMuted}
        onPlayback={report}
        reconnecting={reconnecting}
        onStalled={onStalled}
      />
    </div>
  );
};
