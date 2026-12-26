import { FC } from 'react';
import { Alert02Icon, CheckmarkCircle02Icon } from '@hugeicons/core-free-icons';
import { CreatorVideo } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { useNumbers } from '../useNumbers';
import { useFormats } from './useFormats';
import { isCodecKnown, recommendedBitrate, VideoProblem, videoProblems } from './videoCheck';
import styles from './VideoHealth.module.scss';

const { Creator } = Localization.Platform;

export type VideoHealthProps = {
  // Missing until the software has said what it sends.
  video?: CreatorVideo;
};

// Whether the video arrives well, in words, and what to change if it doesn't.
export const VideoHealth: FC<VideoHealthProps> = ({ video }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();

  if (!video) return <p className={styles.unknown}>{t(Creator.healthUnknown)}</p>;

  const texts: Record<VideoProblem, { title: string; fix: string }> = {
    codec: {
      title: t(Creator.codec, { codec: video.videoCodec }),
      fix: t(Creator.codecFix),
    },
    noSound: { title: t(Creator.noSound), fix: t(Creator.noSoundFix) },
    fewFrames: {
      title: t(Creator.fewFrames),
      fix: t(Creator.fewFramesFix, { count: numbers.exact(Math.round(video.framerate)) }),
    },
    lowBitrate: {
      title: t(Creator.lowBitrate),
      fix: t(Creator.lowBitrateFix, {
        bitrate: formats.bitrate(video.videoBitrate),
        target: formats.bitrate(recommendedBitrate(video)),
      }),
    },
  };
  const problems = videoProblems(video);
  const facts = [
    video.width > 0 && `${video.width} × ${video.height}`,
    video.framerate > 0 && t(Creator.fps, { count: numbers.exact(Math.round(video.framerate)) }),
    video.videoBitrate > 0 && formats.bitrate(video.videoBitrate),
    isCodecKnown(video.videoCodec) && video.videoCodec,
    isCodecKnown(video.audioCodec) && video.audioCodec,
    video.encoder,
  ].filter(Boolean) as string[];

  return (
    <div className={styles.health}>
      {problems.length === 0 ? (
        <p className={styles.good}>
          <Icon icon={CheckmarkCircle02Icon} size={18} />
          {t(Creator.healthGood)}
        </p>
      ) : (
        <ul className={styles.problems}>
          {problems.map(problem => (
            <li key={problem}>
              <Icon icon={Alert02Icon} size={18} />
              <span>
                <strong>{texts[problem].title}</strong>
                <span>{texts[problem].fix}</span>
              </span>
            </li>
          ))}
        </ul>
      )}
      <ul className={styles.facts}>
        {facts.map(fact => (
          <li key={fact}>
            <bdi>{fact}</bdi>
          </li>
        ))}
      </ul>
    </div>
  );
};
