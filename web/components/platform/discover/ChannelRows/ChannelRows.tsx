import { FC } from 'react';
import { ChannelCard } from '../../../../interfaces/platform';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Avatar } from '../../Avatar/Avatar';
import { useFormats } from '../../creator/useFormats';
import { ChannelLink } from '../../links';
import { useNumbers } from '../../useNumbers';
import styles from './ChannelRows.module.scss';

const { Discover, Shell } = Localization.Platform;

// Channels that are off, in little space: who they are and when they were on.
export const ChannelRows: FC<{ channels: ChannelCard[] }> = ({ channels }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const formats = useFormats();
  return (
    <ul className={styles.rows}>
      {channels.map(({ handle, name, avatarUrl, lastLiveAt, followerCount }) => (
        <li key={handle}>
          <ChannelLink handle={handle} className={styles.row}>
            <Avatar name={name} src={avatarUrl} size={44} />
            <span className={styles.words}>
              <span className={styles.name} dir="auto">
                {name}
              </span>
              <span className={styles.meta}>
                {lastLiveAt
                  ? t(Discover.lastLive, { when: formats.ago(lastLiveAt) })
                  : t(Shell.offline)}
              </span>
              <span className={styles.meta}>
                {t(followerCount === 1 ? Discover.followers_one : Discover.followers, {
                  count: numbers.short(followerCount),
                })}
              </span>
            </span>
          </ChannelLink>
        </li>
      ))}
    </ul>
  );
};
