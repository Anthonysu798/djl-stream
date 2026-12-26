import { FC, useEffect, useState } from 'react';
import dynamic from 'next/dynamic';
import { PlayIcon, StopCircleIcon } from '@hugeicons/core-free-icons';
import { ChannelPage } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { AutoplaySetting } from '../../../utils/autoplay';
import { useTranslation } from '../../../utils/useTranslation';
import { Loader } from '../../ui/Loader/Loader';
import { Button } from '../Button/Button';
import styles from './LivePreview.module.scss';

const { Creator } = Localization.Platform;

const StreamPlayer = dynamic(
  () => import('../../video/StreamPlayer/StreamPlayer').then(mod => mod.StreamPlayer),
  { ssr: false },
);

const NEW_PICTURE_EVERY = 20_000;
// The first one takes about 20 seconds, and is not found until then.
const LOOK_AGAIN_AFTER = 4000;

const Picture: FC<{ src: string }> = ({ src }) => {
  const { t } = useTranslation();
  const [version, setVersion] = useState(() => Date.now());
  const [isThere, setIsThere] = useState(false);

  // The address stays the same when there is a new picture.
  useEffect(() => {
    const timer = setInterval(
      () => setVersion(Date.now()),
      isThere ? NEW_PICTURE_EVERY : LOOK_AGAIN_AFTER,
    );
    return () => clearInterval(timer);
  }, [isThere]);

  return (
    <>
      <img
        src={`${src}?${version}`}
        alt={t(Creator.preview)}
        hidden={!isThere}
        onLoad={() => setIsThere(true)}
        onError={() => setIsThere(false)}
      />
      {!isThere && <Loader size={20} />}
    </>
  );
};

export type LivePreviewProps = {
  // The own channel, asked for again now and then. Null until it is there.
  page: ChannelPage | null;
  // The connection of the software is lost, so there is no new video.
  reconnecting: boolean;
};

// The own stream the way viewers get it. A picture until it is played, because
// the video would take from the connection that the stream needs.
export const LivePreview: FC<LivePreviewProps> = ({ page, reconnecting }) => {
  const { t } = useTranslation();
  const [isPlaying, setIsPlaying] = useState(false);
  // The picture stays until the video moves.
  const [isMoving, setIsMoving] = useState(false);
  const picture = page?.channel.thumbnailUrl;
  const playbackUrl = page?.playbackUrl;
  const still = picture ? <Picture src={picture} /> : <Loader size={20} />;
  const hasPlayer = isPlaying && !!playbackUrl;

  return (
    <div className={styles.preview}>
      <div className={styles.screen}>
        {hasPlayer && (
          <div className={styles.player} data-waiting={!isMoving || undefined}>
            <StreamPlayer
              source={playbackUrl}
              thumbnailUrl={picture}
              online
              reconnecting={reconnecting}
              preview
              initiallyMuted
              autoplay={AutoplaySetting.Always}
              title={t(Creator.preview)}
              onPlayback={({ playing }) => setIsMoving(playing)}
            />
          </div>
        )}
        {!(hasPlayer && isMoving) && still}
      </div>
      <Button
        size="small"
        icon={isPlaying ? StopCircleIcon : PlayIcon}
        disabled={!playbackUrl}
        onClick={() => {
          setIsPlaying(!isPlaying);
          setIsMoving(false);
        }}
      >
        {t(isPlaying ? Creator.stopPreview : Creator.playPreview)}
      </Button>
    </div>
  );
};
