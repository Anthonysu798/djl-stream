import { FC } from 'react';
import cn from 'classnames';
import { ChannelCard } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Avatar } from '../../Avatar/Avatar';
import { useFormats } from '../../creator/useFormats';
import { ChannelLink } from '../../links';
import { useCategoryName } from '../../useCategoryName';
import { useNumbers } from '../../useNumbers';
import { Thumbnail } from '../Thumbnail/Thumbnail';
import styles from './StreamCard.module.scss';

const { Discover, Shell } = Localization.Platform;

const MOST_TAGS = 3;

// Says how many people watch, on top of a picture.
export const LiveTag: FC<{ viewers: number; className?: string }> = ({ viewers, className }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  return (
    <span className={cn(styles.live, className)}>
      <span>{t(Shell.live)}</span>
      <span>
        {t(viewers === 1 ? Shell.viewers_one : Shell.viewers, { count: numbers.short(viewers) })}
      </span>
    </span>
  );
};

const minutesSince = (date: string) =>
  Math.max(0, Math.floor((Date.now() - new Date(date).getTime()) / 60_000));

export type StreamCardProps = {
  channel: ChannelCard;
  // For the page of a category, where every card would say the same.
  hideCategory?: boolean;
};

// A channel in a grid. All of it is one link.
export const StreamCard: FC<StreamCardProps> = ({ channel, hideCategory = false }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();
  const categoryName = useCategoryName();
  const { handle, name, avatarUrl, title, category, tags, isLive, viewers, startedAt } = channel;

  const lastLive = channel.lastLiveAt
    ? t(Discover.lastLive, { when: formats.ago(channel.lastLiveAt) })
    : t(Shell.offline);
  const watching = t(viewers === 1 ? Shell.viewers_one : Shell.viewers, {
    count: numbers.exact(viewers),
  });
  const what = !hideCategory && category && categoryName(category);
  const label = [
    title,
    name,
    what,
    channel.mature && t(Discover.mature),
    ...(isLive ? [t(Shell.live), watching] : [lastLive]),
  ]
    .filter(Boolean)
    .join(', ');

  return (
    <ChannelLink handle={handle} className={styles.card} aria-label={label}>
      <span className={styles.picture}>
        <Thumbnail channel={channel} className={styles.thumbnail} />
        {isLive ? (
          <LiveTag viewers={viewers} className={styles.state} />
        ) : (
          <span className={cn(styles.chip, styles.state)}>{lastLive}</span>
        )}
        {isLive && startedAt && (
          <span className={cn(styles.chip, styles.duration)}>
            {formats.minutes(minutesSince(startedAt))}
          </span>
        )}
      </span>
      <span className={styles.about}>
        <Avatar name={name} src={avatarUrl} size={40} />
        <span className={styles.words}>
          <span className={styles.title} dir="auto">
            {title || name}
          </span>
          {title && (
            <span className={styles.name} dir="auto">
              {name}
            </span>
          )}
          {what && <span className={styles.category}>{what}</span>}
          {isLive && tags.length > 0 && (
            <span className={styles.tags}>
              {tags.slice(0, MOST_TAGS).map(tag => (
                <span key={tag} dir="auto">
                  {tag}
                </span>
              ))}
            </span>
          )}
        </span>
      </span>
    </ChannelLink>
  );
};
