import { FC, useEffect, useState } from 'react';
import { ChannelCard } from '../../../../interfaces/platform';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { CategoryCover } from '../../discover/CategoryCover/CategoryCover';
import { StreamCard } from '../../discover/StreamCard/StreamCard';
import styles from './AuthAside.module.scss';

const SHOWN = 3;
const COVERS = ['dj-sets', 'just-chatting', 'music', 'games', 'art', 'irl'];
const WIDE = '(width >= 1024px)';

// What there is to sign in for: channels that are live, or the pictures of the
// categories while nobody is.
export const AuthAside: FC = () => {
  const { t } = useTranslation();
  const [channels, setChannels] = useState<ChannelCard[]>();

  useEffect(() => {
    // Small screens don't show it, so they don't load it.
    if (!window.matchMedia(WIDE).matches) return;
    platformApi
      .getChannels({ limit: SHOWN * 2 })
      .then(list => setChannels(list.channels.filter(channel => !channel.mature).slice(0, SHOWN)))
      .catch(() => setChannels([]));
  }, []);

  if (!channels) return <div className={styles.aside} />;

  if (channels.length === 0) {
    return (
      <div className={styles.aside} aria-hidden="true">
        <div className={styles.covers}>
          {COVERS.map(slug => (
            <CategoryCover key={slug} slug={slug} />
          ))}
        </div>
      </div>
    );
  }

  return (
    <aside className={styles.aside} aria-labelledby="auth-live">
      <div className={styles.live} data-count={channels.length}>
        <h2 id="auth-live">{t(Localization.Platform.Account.liveNow)}</h2>
        {channels.map(channel => (
          <StreamCard key={channel.handle} channel={channel} />
        ))}
      </div>
    </aside>
  );
};
