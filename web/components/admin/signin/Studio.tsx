import { FC } from 'react';
import { useSelectedLanguage } from '../../../utils/i18n';
import { formatTimeAgo } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { DotField } from '../../ui/DotField/DotField';
import { LiveBadge } from '../../ui/LiveBadge/LiveBadge';
import { StreamPreview } from '../overview/StreamPreview';
import { Uptime } from '../shell/Uptime';
import type { SignInMood } from './SignInForm';
import styles from './Studio.module.scss';

export type StreamState = {
  online: boolean;
  streamTitle?: string;
  lastConnectTime?: string | null;
  lastDisconnectTime?: string | null;
};

export type StudioProps = {
  name: string;
  // Absent until the server has answered.
  stream?: StreamState;
  mood?: SignInMood;
};

const { SignIn } = Localization.Admin;

// The room behind the sign-in form. On air, the monitor lights it with what is
// going out right now. Off air, one lamp is left on, and it answers the form.
// The lamp is after Aceternity UI's, for the idea only: none of its code is here.
export const Studio: FC<StudioProps> = ({ name, stream, mood = 'idle' }) => {
  const { t } = useTranslation();
  const { lang } = useSelectedLanguage();
  const online = !!stream?.online;
  const lastLive = stream?.lastDisconnectTime;

  const caption = () => {
    if (!stream) return '';
    if (online) return stream.streamTitle || '';
    if (!lastLive) return t(SignIn.notLiveYet);
    return t(SignIn.lastLive, { time: formatTimeAgo(lastLive, lang) });
  };

  return (
    <section
      className={styles.studio}
      data-online={online || undefined}
      data-mood={mood}
      aria-label={t(SignIn.studio)}
    >
      <DotField className={styles.dots} />
      <div className={styles.light} aria-hidden="true">
        <div className={styles.beam} />
        <div className={styles.pool} />
      </div>
      <div className={styles.lamp} aria-hidden="true" />

      <div className={styles.stand}>
        {online && <img src="/thumbnail.jpg" alt="" className={styles.spill} />}
        <div className={styles.monitor}>
          {online ? (
            <StreamPreview />
          ) : (
            <div className={styles.screen}>
              <img src="/logo" alt="" className={styles.logo} />
              {stream && <LiveBadge online={false} onMedia className={styles.badge} />}
            </div>
          )}
        </div>
        <div className={styles.caption}>
          <span className={styles.name}>{name}</span>
          <span className={styles.detail}>{caption()}</span>
          {online && stream.lastConnectTime && (
            <Uptime since={stream.lastConnectTime} className={styles.time} />
          )}
        </div>
      </div>
    </section>
  );
};
