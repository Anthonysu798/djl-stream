import { FC, useState } from 'react';
import { ArrowUpRight01Icon } from '@hugeicons/core-free-icons';
import { PlatformApiError } from '../../../services/platform-api';
import { Localization } from '../../../types/localization';
import { resolveAutoplaySetting, AutoplaySetting } from '../../../utils/autoplay';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import { Loader } from '../../ui/Loader/Loader';
import type { Playback } from '../../video/StreamPlayer/StreamPlayer';
import { Avatar } from '../Avatar/Avatar';
import { useFormats } from '../creator/useFormats';
import { errorKey } from '../errors';
import { PageHead } from '../info/PageHead';
import { ChannelStage } from './ChannelStage';
import { useChannel } from './useChannel';
import { useWatching } from './useWatching';
import styles from './Embeds.module.scss';

const { Channel } = Localization.Platform;

export type ChannelVideoEmbedProps = {
  handle: string;
  initiallyMuted: boolean;
  autoplay?: string;
};

// The video of a channel for other websites. It fills the frame it was given.
export const ChannelVideoEmbed: FC<ChannelVideoEmbedProps> = ({
  handle,
  initiallyMuted,
  autoplay,
}) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const { page, error, setViewers, setIsStalled } = useChannel(handle, undefined);
  const [playback, setPlayback] = useState<Playback>({ playing: false, audible: false });

  useWatching(
    handle,
    !!page && (page.channel.isLive || playback.playing),
    playback.audible,
    setViewers,
  );

  if (!page) {
    return (
      <div className={styles.frame}>
        {error ? (
          <p>
            {error instanceof PlatformApiError && error.status === 404
              ? t(Channel.missingTitle, { name: handle })
              : t(errorKey(error))}
          </p>
        ) : (
          <Loader>{t(Localization.Frontend.Page.connecting)}</Loader>
        )}
      </div>
    );
  }

  const { channel } = page;
  return (
    <div className={styles.video}>
      <PageHead title={channel.name} isPrivate />
      <ChannelStage
        page={page}
        onPlayback={setPlayback}
        onStalled={setIsStalled}
        initiallyMuted={initiallyMuted}
        autoplay={resolveAutoplaySetting(autoplay, AutoplaySetting.Off)}
        isEmbed
        offline={
          <div className={styles.frame}>
            <Avatar name={channel.name} src={channel.avatarUrl} size={64} />
            <h1>{t(Channel.offlineTitle, { name: channel.name })}</h1>
            <p>
              {channel.lastLiveAt
                ? t(Channel.lastLive, { time: formats.ago(channel.lastLiveAt) })
                : t(Channel.neverLive)}
            </p>
            <a href={`/${channel.handle}/`} target="_blank" rel="noopener">
              {t(Channel.openChannel)}
              <Icon icon={ArrowUpRight01Icon} size={16} />
            </a>
          </div>
        }
      />
    </div>
  );
};
