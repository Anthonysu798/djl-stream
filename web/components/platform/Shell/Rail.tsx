import { FC, useRef, useState } from 'react';
import { useRouter } from 'next/router';
import { Tooltip } from 'antd';
import { useAtomValue } from 'jotai';
import { SidebarLeft01Icon } from '@hugeicons/core-free-icons';
import { ChannelCard } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { textDirectionAtom } from '../../theme/uiTheme';
import { Icon } from '../../ui/Icon/Icon';
import { Avatar } from '../Avatar/Avatar';
import { ChannelLink, useAddressName } from '../links';
import { useSession } from '../session';
import { useCategoryName } from '../useCategoryName';
import { useNumbers } from '../useNumbers';
import { useChannelLists } from './useChannelLists';
import { useRail } from './useRail';
import styles from './Rail.module.scss';

const { Shell } = Localization.Platform;

// How many channels a section shows before "Show more".
const FIRST = 8;

const RailChannel: FC<{ channel: ChannelCard }> = ({ channel }) => {
  const { t } = useTranslation();
  const numbers = useNumbers();
  const categoryName = useCategoryName();
  const { pathname } = useRouter();
  const direction = useAtomValue(textDirectionAtom);
  const row = useRef<HTMLLIElement>(null);
  const [hinted, setHinted] = useState(false);
  const { handle, name, title, avatarUrl, isLive, category } = channel;
  const isHere = useAddressName() === handle && pathname === '/channel';
  const viewers = t(channel.viewers === 1 ? Shell.viewers_one : Shell.viewers, {
    count: numbers.exact(channel.viewers),
  });
  // The folded rail shows no names, and the open one cuts off long titles.
  const hint = (
    <span className={styles.hint}>
      <b>{name}</b>
      {isLive ? (
        <>
          {title && <span>{title}</span>}
          <span>{[category && categoryName(category), viewers].filter(Boolean).join(' · ')}</span>
        </>
      ) : (
        <span>{t(Shell.offline)}</span>
      )}
    </span>
  );

  return (
    <Tooltip
      title={hint}
      placement={direction === 'rtl' ? 'left' : 'right'}
      trigger={['hover', 'focus']}
      open={hinted}
      onOpenChange={open => setHinted(open && (isLive || row.current.clientWidth < 100))}
    >
      <li ref={row}>
        <ChannelLink
          handle={handle}
          className={styles.channel}
          data-offline={!isLive || undefined}
          aria-current={isHere ? 'page' : undefined}
        >
          <Avatar name={name} src={avatarUrl} size={32} />
          <span className={styles.who}>
            <span className={styles.name}>{name}</span>
            {isLive && category && (
              <span className={styles.category}>{categoryName(category)}</span>
            )}
          </span>
          {isLive ? (
            <span className={styles.viewers}>
              <span aria-hidden="true">{numbers.short(channel.viewers)}</span>
              <span className="visually-hidden">{viewers}</span>
            </span>
          ) : (
            <span className={styles.offline}>{t(Shell.offline)}</span>
          )}
        </ChannelLink>
      </li>
    </Tooltip>
  );
};

const RailSection: FC<{ title: string; empty: string; channels: ChannelCard[] }> = ({
  title,
  empty,
  channels,
}) => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const shown = open ? channels : channels.slice(0, FIRST);
  return (
    <section className={styles.section}>
      <h2 className={styles.title}>{title}</h2>
      {channels.length === 0 ? (
        <p className={styles.empty}>{empty}</p>
      ) : (
        <ul>
          {shown.map(channel => (
            <RailChannel key={channel.handle} channel={channel} />
          ))}
        </ul>
      )}
      {channels.length > FIRST && (
        <button
          type="button"
          className={styles.more}
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          {t(open ? Shell.showLess : Shell.showMore)}
        </button>
      )}
    </section>
  );
};

// The shape of the list while it is loaded.
const RailSkeleton: FC = () => (
  <div className={styles.waiting} aria-hidden="true">
    {Array.from({ length: 5 }, (_, index) => (
      <span key={index} />
    ))}
  </div>
);

// The channels beside every page: the followed ones, then who else is live.
export const Rail: FC = () => {
  const { t } = useTranslation();
  const { account } = useSession();
  const { followed, live, known } = useChannelLists();
  const [folded, toggle] = useRail();
  const followedHandles = new Set(followed.map(({ handle }) => handle));

  return (
    <nav className={styles.rail} aria-label={t(Shell.channels)}>
      <button
        type="button"
        className={styles.toggle}
        onClick={toggle}
        aria-expanded={!folded}
        aria-label={t(folded ? Shell.expand : Shell.collapse)}
      >
        <Icon icon={SidebarLeft01Icon} size={18} />
      </button>
      {!known && <RailSkeleton />}
      {known && account && (
        <RailSection title={t(Shell.following)} empty={t(Shell.noFollows)} channels={followed} />
      )}
      {known && (
        <RailSection
          title={t(Shell.recommended)}
          empty={t(Shell.nobodyLive)}
          channels={live.filter(({ handle }) => !followedHandles.has(handle))}
        />
      )}
    </nav>
  );
};
