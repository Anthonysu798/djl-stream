import { FC, useEffect, useState } from 'react';
import { ChannelCard } from '../../../interfaces/platform';
import { platformApi } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { StreamCard } from '../discover/StreamCard/StreamCard';
import styles from './LiveElsewhere.module.scss';

const MOST = 4;

export type LiveElsewhereProps = {
  // The channel that somebody is on already.
  handle: string;
};

// Who can be watched instead.
export const LiveElsewhere: FC<LiveElsewhereProps> = ({ handle }) => {
  const { t } = useTranslation();
  const [channels, setChannels] = useState<ChannelCard[]>([]);

  useEffect(() => {
    let isCurrent = true;
    platformApi
      .getChannels({ state: 'live', limit: MOST + 1 })
      .then(answer => {
        if (isCurrent) setChannels(answer.channels);
      })
      // Without them, the page is only shorter.
      .catch(() => undefined);
    return () => {
      isCurrent = false;
    };
  }, []);

  const shown = channels.filter(channel => channel.handle !== handle).slice(0, MOST);
  if (!shown.length) return null;

  return (
    <section className={styles.others}>
      <h2>{t(Localization.Platform.Channel.elsewhere)}</h2>
      <ul>
        {shown.map(channel => (
          <li key={channel.handle}>
            <StreamCard channel={channel} />
          </li>
        ))}
      </ul>
    </section>
  );
};
