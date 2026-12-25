import { FC } from 'react';
import { ChannelPage } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { formatLinkHostname } from '../../../utils/format';
import { useTranslation } from '../../../utils/useTranslation';
import { useFormats } from '../creator/useFormats';
import { useNumbers } from '../useNumbers';
import styles from './AboutPanel.module.scss';

const { Channel } = Localization.Platform;
const { followers } = Localization.Frontend.Page;

// Only addresses of web pages. A link comes from somebody else.
const isWebPage = (url: string) => /^https?:\/\//i.test(url);

const shortAddress = (url: string) => {
  const host = formatLinkHostname(url).replace(/^www\./, '');
  try {
    const path = decodeURI(new URL(url).pathname).replace(/\/$/, '');
    return host + path;
  } catch {
    return host;
  }
};

// Who the channel belongs to, in their own words and in a few facts.
export const AboutPanel: FC<{ page: ChannelPage }> = ({ page }) => {
  const { t } = useTranslation();
  const formats = useFormats();
  const numbers = useNumbers();
  const { channel, bio, links, createdAt, level, chat } = page;
  const pages = links.filter(({ url }) => isWebPage(url));

  return (
    <div className={styles.about}>
      <div className={styles.words}>
        <p className={bio ? styles.bio : styles.none}>
          <bdi>{bio || t(Channel.noBio, { name: channel.name })}</bdi>
        </p>
        {chat.rules && (
          <section>
            <h2>{t(Channel.chatRules)}</h2>
            <p className={styles.rules}>
              <bdi>{chat.rules}</bdi>
            </p>
          </section>
        )}
      </div>
      <dl className={styles.facts}>
        <div>
          <dt>{t(followers)}</dt>
          <dd>{numbers.exact(channel.followerCount)}</dd>
        </div>
        <div>
          <dt>{t(Channel.levelLabel)}</dt>
          <dd>{numbers.exact(level)}</dd>
        </div>
        <div>
          <dt>{t(Channel.joined)}</dt>
          <dd>{formats.date(createdAt)}</dd>
        </div>
        {pages.length > 0 && (
          <div className={styles.links}>
            <dt>{t(Channel.links)}</dt>
            {pages.map(({ url }) => (
              <dd key={url}>
                <a href={url} target="_blank" rel="noopener noreferrer nofollow ugc">
                  <bdi>{shortAddress(url)}</bdi>
                </a>
              </dd>
            ))}
          </div>
        )}
      </dl>
    </div>
  );
};
