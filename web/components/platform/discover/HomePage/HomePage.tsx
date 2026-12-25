import { FC } from 'react';
import { ChannelCard, ChannelList } from '../../../../interfaces/platform';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { usePlatformInfo, useSession } from '../../session';
import { ChannelRows } from '../ChannelRows/ChannelRows';
import { CategoryTiles, CategoryTilesSkeleton } from '../CategoryTiles/CategoryTiles';
import { Featured, FeaturedSkeleton } from '../Featured/Featured';
import { useFeatured } from '../Featured/useFeatured';
import { LoadFailed, Notice } from '../Notice/Notice';
import { Section } from '../Section/Section';
import { StreamGrid, StreamGridSkeleton } from '../StreamCard/StreamGrid';
import { useLoaded } from '../useLoaded';
import { GuestLine } from './GuestLine';
import styles from './HomePage.module.scss';

const { Discover, Shell } = Localization.Platform;

const REFRESH_EVERY = 60_000;
// One at the top, and 12 below it, which fill whole rows of 2, 3, 4 and 6.
const LIVE = 13;
const CATEGORIES = 8;
const RECENT = 8;

// Undefined until it is known who was live.
const useRecentlyLive = (live: ChannelList | undefined): ChannelCard[] | undefined => {
  // The server puts live channels first and then the ones that stopped last.
  const { data, error } = useLoaded(live ? 'recently-live' : null, () =>
    platformApi.getChannels({ state: 'all', offset: live.total, limit: RECENT }),
  );
  if (error) return [];
  return data?.channels.filter(({ isLive, lastLiveAt }) => !isLive && lastLiveAt);
};

const GO_LIVE = { href: '/dashboard', label: Shell.goLive };
const SIGN_UP = { href: '/signup', label: Shell.signUp };
const SIGN_IN = { href: '/signin', label: Shell.signIn };

const NobodyLive: FC<{ hasRecent: boolean }> = ({ hasRecent }) => {
  const { t } = useTranslation();
  const { account } = useSession();
  const info = usePlatformInfo();
  const guestStep = info?.signupsOpen === false ? SIGN_IN : SIGN_UP;
  const step = account ? GO_LIVE : guestStep;
  const guestText = step === SIGN_UP ? Discover.nobodyLiveGuestText : undefined;
  // Points at the list below, so only where there is one.
  const text = hasRecent && step !== SIGN_IN ? Discover.nobodyLiveText : guestText;
  return (
    <div className={styles.nobody}>
      <Notice
        picture="talk-shows"
        title={t(Discover.nobodyLive)}
        actions={
          <>
            <Button variant="primary" size="large" href={step.href}>
              {t(step.label)}
            </Button>
            <Button size="large" href="/browse">
              {t(Shell.browse)}
            </Button>
          </>
        }
      >
        {text && t(text)}
      </Notice>
    </div>
  );
};

// What visitors see first: who is live, what about, and who was live lately.
export const HomePage: FC = () => {
  const { t } = useTranslation();
  const { known } = useSession();
  const live = useLoaded(
    'live',
    () => platformApi.getChannels({ state: 'live', sort: 'viewers', limit: LIVE }),
    REFRESH_EVERY,
  );
  const categories = useLoaded('categories', platformApi.getCategories, REFRESH_EVERY).data;
  const recent = useRecentlyLive(live.data);
  const channels = live.data?.channels ?? [];
  const featured = useFeatured(channels);

  if (live.error) return <LoadFailed error={live.error} retry={live.retry} />;

  const isQuiet = live.data !== undefined && channels.length === 0;
  // What a quiet page says depends on who is here and on who was live.
  const isLoading = !live.data || (isQuiet && !(known && recent));
  // The first one is at the top already.
  const others = channels.filter(({ handle }) => handle !== featured[0].handle);
  return (
    <>
      <h1 className="visually-hidden">{t(Shell.home)}</h1>
      {isLoading && (
        <div className={styles.waiting}>
          <FeaturedSkeleton />
          <Section title={t(Discover.liveNow)}>
            <StreamGridSkeleton />
          </Section>
        </div>
      )}
      {featured.length > 0 && (
        <>
          <Featured channels={featured} />
          <GuestLine />
        </>
      )}
      {isQuiet && !isLoading && <NobodyLive hasRecent={recent.length > 0} />}

      {others.length > 0 && (
        <Section title={t(Discover.liveNow)} href={{ pathname: '/browse', query: { tab: 'live' } }}>
          <StreamGrid channels={others} short />
        </Section>
      )}

      {/* The next best thing where nobody is live. */}
      {isQuiet && recent?.length > 0 && (
        <Section title={t(Discover.recentlyLive)}>
          <StreamGrid channels={recent} short />
        </Section>
      )}

      {categories?.length !== 0 && (
        <Section title={t(Discover.categories)} href="/browse">
          {categories ? (
            <CategoryTiles categories={categories.slice(0, CATEGORIES)} row />
          ) : (
            <CategoryTilesSkeleton count={CATEGORIES} row />
          )}
        </Section>
      )}

      {!isQuiet && recent?.length > 0 && (
        <Section title={t(Discover.recentlyLive)}>
          <ChannelRows channels={recent} />
        </Section>
      )}
    </>
  );
};
