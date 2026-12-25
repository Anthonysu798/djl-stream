import { FC, useRef, useState } from 'react';
import dynamic from 'next/dynamic';
import { ArrowLeft01Icon, ArrowRight01Icon, PauseIcon, PlayIcon } from '@hugeicons/core-free-icons';
import { ChannelCard, ChannelPage } from '../../../../interfaces/platform';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { AutoplaySetting } from '../../../../utils/autoplay';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { Avatar } from '../../Avatar/Avatar';
import { Button } from '../../Button/Button';
import { CategoryLink, ChannelLink, channelRoute } from '../../links';
import { useCategoryName } from '../../useCategoryName';
import { LiveTag } from '../StreamCard/StreamCard';
import { Thumbnail } from '../Thumbnail/Thumbnail';
import { useInView } from '../useInView';
import { useLoaded } from '../useLoaded';
import { ChatPreview } from './ChatPreview';
import styles from './Featured.module.scss';

const { Discover } = Localization.Platform;

const StreamPlayer = dynamic(
  () => import('../../../video/StreamPlayer/StreamPlayer').then(mod => mod.StreamPlayer),
  { ssr: false },
);

// The moving picture of a channel, without sound. The thumbnail stays in front
// until there is video, so a channel that can't be played still shows something.
const Preview: FC<{ channel: ChannelCard }> = ({ channel }) => {
  const { t } = useTranslation();
  const root = useRef<HTMLDivElement>(null);
  const inView = useInView(root);
  const [isPlaying, setIsPlaying] = useState(false);
  const mayPlay = !channel.mature;
  const { data } = useLoaded<ChannelPage>(mayPlay ? `channel:${channel.handle}` : null, () =>
    platformApi.getChannel(channel.handle),
  );
  const source = data?.playbackUrl;

  const toggle = () => {
    const video = root.current?.querySelector('video');
    if (isPlaying) video?.pause();
    // The browser may refuse, and then the button still says "play".
    else video?.play().catch(() => undefined);
  };

  return (
    <div ref={root} className={styles.picture} data-playing={isPlaying || undefined}>
      {source && inView && (
        <StreamPlayer
          source={source}
          online
          preview
          initiallyMuted
          autoplay={AutoplaySetting.Always}
          title={channel.title}
          className={styles.player}
          onPlayback={({ playing }) => setIsPlaying(playing)}
        />
      )}
      <Thumbnail channel={channel} className={styles.still} />
      {/* The button below says the same for everybody who doesn't point. */}
      <ChannelLink handle={channel.handle} className={styles.cover} tabIndex={-1} aria-hidden>
        {null}
      </ChannelLink>
      <LiveTag viewers={channel.viewers} className={styles.live} />
      {source && (
        <button
          type="button"
          className={styles.toggle}
          onClick={toggle}
          aria-label={t(isPlaying ? Discover.pause : Discover.play)}
        >
          <Icon icon={isPlaying ? PauseIcon : PlayIcon} size={18} />
        </button>
      )}
    </div>
  );
};

export type FeaturedProps = {
  // Live channels, in the order in which they take turns.
  channels: ChannelCard[];
};

// The top of the home page: one live channel with its chat, and the way to the
// next ones.
export const Featured: FC<FeaturedProps> = ({ channels }) => {
  const { t } = useTranslation();
  const categoryName = useCategoryName();
  const [chosen, setChosen] = useState<string | null>(null);

  const index = Math.max(
    0,
    channels.findIndex(({ handle }) => handle === chosen),
  );
  const channel = channels[index];
  const step = (by: number) =>
    setChosen(channels[(index + by + channels.length) % channels.length].handle);

  return (
    <div className={styles.frame}>
      <section className={styles.stage} aria-label={t(Discover.featured)}>
        <Preview key={channel.handle} channel={channel} />
        <div className={styles.info}>
          <Avatar name={channel.name} src={channel.avatarUrl} size={48} live />
          {/* A title and a picture lead to their channel everywhere. */}
          <ChannelLink handle={channel.handle} className={styles.cover} tabIndex={-1} aria-hidden>
            {null}
          </ChannelLink>
          <div className={styles.words} aria-live="polite">
            <h2 title={channel.title}>{channel.title || channel.name}</h2>
            <p>
              {channel.title && <span className={styles.name}>{channel.name}</span>}
              {channel.category && (
                <CategoryLink slug={channel.category.slug} className={styles.category}>
                  {categoryName(channel.category)}
                </CategoryLink>
              )}
            </p>
          </div>
          <Button variant="primary" {...channelRoute(channel.handle)} className={styles.open}>
            {t(Discover.openChannel)}
          </Button>
        </div>
        <ChatPreview key={`chat-${channel.handle}`} handle={channel.handle} />
        {channels.length > 1 && (
          <div className={styles.steps}>
            <button
              type="button"
              className={styles.arrow}
              onClick={() => step(-1)}
              aria-label={t(Discover.previousChannel)}
            >
              <Icon icon={ArrowLeft01Icon} size={20} />
            </button>
            <ul>
              {channels.map(({ handle, name, avatarUrl }) => (
                <li key={handle}>
                  <button
                    type="button"
                    onClick={() => setChosen(handle)}
                    aria-label={name}
                    aria-current={handle === channel.handle || undefined}
                    title={name}
                  >
                    <Avatar name={name} src={avatarUrl} size={32} />
                  </button>
                </li>
              ))}
            </ul>
            <button
              type="button"
              className={styles.arrow}
              onClick={() => step(1)}
              aria-label={t(Discover.nextChannel)}
            >
              <Icon icon={ArrowRight01Icon} size={20} />
            </button>
          </div>
        )}
      </section>
    </div>
  );
};

// The shape of it while it is loaded.
export const FeaturedSkeleton: FC = () => (
  <div className={styles.frame} aria-hidden="true">
    <div className={styles.stage}>
      <div className={styles.picture} />
      <div className={styles.info} />
      <div className={styles.chat} />
    </div>
  </div>
);
