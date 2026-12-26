import { FC, useEffect, useRef, useState } from 'react';
import cn from 'classnames';
import { ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { ChannelCard } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { Avatar } from '../../Avatar/Avatar';
import { CategoryCover } from '../CategoryCover/CategoryCover';
import { useInView } from '../useInView';
import styles from './Thumbnail.module.scss';

const REFRESH_EVERY = 60_000;

const withTime = (url: string) => `${url}${url.includes('?') ? '&' : '?'}t=${Date.now()}`;

export type ThumbnailProps = {
  channel: Pick<
    ChannelCard,
    'name' | 'avatarUrl' | 'thumbnailUrl' | 'category' | 'mature' | 'isLive'
  >;
  className?: string;
};

// The picture of a channel, 16 by 9: a recent moment of a live one, and the
// category in the dark for one that is off. The profile picture stands in for
// both.
export const Thumbnail: FC<ThumbnailProps> = ({ channel, className }) => {
  const { t } = useTranslation();
  const { name, avatarUrl, category, mature, isLive } = channel;
  const url = isLive ? channel.thumbnailUrl : undefined;
  const root = useRef<HTMLSpanElement>(null);
  const inView = useInView(root);
  const [src, setSrc] = useState(url);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setSrc(url);
    setFailed(false);
  }, [url]);

  // The next picture is loaded beside the one that shows, so that nothing
  // flickers and one that can't be loaded changes nothing.
  useEffect(() => {
    if (!url || !inView) return undefined;
    let stopped = false;
    const timer = setInterval(() => {
      if (document.visibilityState !== 'visible') return;
      const next = new Image();
      next.onload = () => {
        if (stopped) return;
        setSrc(next.src);
        setFailed(false);
      };
      next.src = withTime(url);
    }, REFRESH_EVERY);
    return () => {
      stopped = true;
      clearInterval(timer);
    };
  }, [url, inView]);

  const shows = src && !failed;
  return (
    <span
      ref={root}
      className={cn(styles.thumbnail, className)}
      data-mature={(shows && mature) || undefined}
    >
      {shows && (
        <img src={src} alt="" loading="lazy" decoding="async" onError={() => setFailed(true)} />
      )}
      {!shows && !isLive && category && <CategoryCover slug={category.slug} off />}
      {!shows && (isLive || !category) && <Avatar name={name} src={avatarUrl} size={64} />}
      {shows && mature && (
        <span className={styles.mature}>
          <Icon icon={ViewOffSlashIcon} size={20} />
          {t(Localization.Platform.Discover.mature)}
        </span>
      )}
    </span>
  );
};
