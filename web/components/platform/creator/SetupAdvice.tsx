import { FC } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { useNumbers } from '../useNumbers';
import { useFormats } from './useFormats';
import { VIDEO_SETTINGS } from './videoCheck';
import styles from './SetupAdvice.module.scss';

const { Creator } = Localization.Platform;

const AUDIO_BITRATE = 160;
const KEYFRAME_SECONDS = 2;

// What to set in the broadcasting software. The names of things there, like CBR,
// are not translated because the software does not translate them either.
export const SetupAdvice: FC = () => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();

  return (
    <div className={styles.advice}>
      <table>
        <thead>
          <tr>
            <th scope="col">{t(Creator.picture)}</th>
            <th scope="col">{t(Creator.videoBitrate)}</th>
          </tr>
        </thead>
        <tbody>
          {VIDEO_SETTINGS.map(({ width, height, fps, bitrate }) => (
            <tr key={`${height}-${fps}`}>
              <th scope="row">
                <span dir="ltr">
                  {width} × {height}
                </span>
                <span>{t(Creator.fps, { count: numbers.exact(fps) })}</span>
              </th>
              <td>{formats.bitrate(bitrate)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <dl>
        <div>
          <dt>{t(Creator.encoder)}</dt>
          <dd>H.264</dd>
        </div>
        <div>
          <dt>{t(Creator.rateControl)}</dt>
          <dd>CBR</dd>
        </div>
        <div>
          <dt>{t(Creator.keyframes)}</dt>
          <dd>{formats.seconds(KEYFRAME_SECONDS)}</dd>
        </div>
        <div>
          <dt>{t(Creator.audioBitrate)}</dt>
          <dd>{formats.bitrate(AUDIO_BITRATE)}</dd>
        </div>
      </dl>
      <p>{t(Creator.adviceHint)}</p>
    </div>
  );
};
