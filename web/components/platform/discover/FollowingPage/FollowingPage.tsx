import { FC, useEffect } from 'react';
import { platformApi } from '../../../../services/platform-api';
import { Localization } from '../../../../types/localization';
import { useTranslation } from '../../../../utils/useTranslation';
import { Button } from '../../Button/Button';
import { usePlatformInfo, useSession } from '../../session';
import { FOLLOWS_CHANGED } from '../../Shell/useChannelLists';
import { ChannelRows } from '../ChannelRows/ChannelRows';
import { LoadFailed, Notice } from '../Notice/Notice';
import { Section } from '../Section/Section';
import { StreamGrid, StreamGridSkeleton } from '../StreamCard/StreamGrid';
import { useLoaded } from '../useLoaded';
import styles from './FollowingPage.module.scss';

const { Discover, Shell } = Localization.Platform;

const REFRESH_EVERY = 60_000;
const SUGGESTIONS = 8;

const Suggestions: FC = () => {
  const { t } = useTranslation();
  const { data } = useLoaded('suggestions', () =>
    platformApi.getChannels({ state: 'live', limit: SUGGESTIONS }),
  );
  if (!data?.channels.length) return null;
  return (
    <Section title={t(Discover.liveNow)} href={{ pathname: '/browse', query: { tab: 'live' } }}>
      <StreamGrid channels={data.channels} short />
    </Section>
  );
};

const Followed: FC<{ accountId: string }> = ({ accountId }) => {
  const { t } = useTranslation();
  const { data, error, retry } = useLoaded(
    `following:${accountId}`,
    platformApi.getFollowedChannels,
    REFRESH_EVERY,
  );

  useEffect(() => {
    window.addEventListener(FOLLOWS_CHANGED, retry);
    return () => window.removeEventListener(FOLLOWS_CHANGED, retry);
  }, [retry]);

  if (error) return <LoadFailed error={error} retry={retry} />;
  if (!data) return <StreamGridSkeleton count={4} />;
  if (data.channels.length === 0) {
    return (
      <>
        <Notice title={t(Discover.followingNone)}>{t(Discover.followingNoneText)}</Notice>
        <Suggestions />
      </>
    );
  }

  const live = data.channels.filter(({ isLive }) => isLive);
  const others = data.channels.filter(({ isLive }) => !isLive);
  return (
    <div>
      <Section title={t(Discover.liveNow)}>
        {live.length > 0 ? (
          <StreamGrid channels={live} />
        ) : (
          <p className={styles.none}>{t(Discover.followingNoneLive)}</p>
        )}
      </Section>
      {others.length > 0 && (
        <Section title={t(Shell.offline)}>
          <ChannelRows channels={others} />
        </Section>
      )}
    </div>
  );
};

export const FollowingPage: FC = () => {
  const { t } = useTranslation();
  const { known, account } = useSession();
  const signupsOpen = usePlatformInfo()?.signupsOpen !== false;
  return (
    <>
      <h1 className={styles.title}>{t(Shell.following)}</h1>
      {!known && <StreamGridSkeleton count={4} />}
      {account && <Followed accountId={account.id} />}
      {known && !account && (
        <>
          <Notice
            title={t(Discover.followingGuest)}
            actions={
              <>
                <Button variant="primary" href="/signin?next=/following">
                  {t(Shell.signIn)}
                </Button>
                {signupsOpen && <Button href="/signup">{t(Shell.signUp)}</Button>}
              </>
            }
          >
            {t(Discover.followingGuestText)}
          </Notice>
          <Suggestions />
        </>
      )}
    </>
  );
};
