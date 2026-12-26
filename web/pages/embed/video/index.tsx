/* eslint-disable react/no-unknown-property */
import { FC, useEffect } from 'react';
import { useAtomValue } from 'jotai';
import { useRouter } from 'next/router';
import {
  clientConfigStateAtom,
  ClientConfigStore,
  isClientConfigLoadedAtom,
  isOnlineSelector,
  serverStatusState,
  appStateAtom,
} from '../../../components/stores/ClientConfigStore';
import { ChannelVideoEmbed } from '../../../components/platform/channel/ChannelVideoEmbed';
import { useEmbedChannel } from '../../../components/platform/channel/useEmbedChannel';
import { Loader } from '../../../components/ui/Loader/Loader';
import { Statusbar } from '../../../components/ui/Statusbar/Statusbar';
import { OWN_STREAM, StreamPlayer } from '../../../components/video/StreamPlayer/StreamPlayer';
import { Theme } from '../../../components/theme/Theme';
import styles from './VideoEmbed.module.scss';
import { OfflineEmbed } from '../../../components/ui/OfflineEmbed/OfflineEmbed';
import { resolveAutoplaySetting } from '../../../utils/autoplay';

const readQuery = (path: string) =>
  Object.fromEntries(new URLSearchParams(path.split('?')[1] ?? '')) as Record<string, string>;

// The server's own stream.
const OwnVideoEmbed: FC<{ query: Record<string, string> }> = ({ query }) => {
  const status = useAtomValue(serverStatusState);
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const appState = useAtomValue(appStateAtom);
  const configLoaded = useAtomValue(isClientConfigLoadedAtom);

  const { name, summary, offlineMessage, federation, autoplay } = clientConfig;

  const { viewerCount, lastConnectTime, lastDisconnectTime, streamTitle } = status;
  const online = useAtomValue(isOnlineSelector);
  const { enabled: socialEnabled } = federation;

  const initiallyMuted = query.initiallyMuted === 'true';
  // An embed may override the instance autoplay setting via ?autoplay=,
  // falling back to the configured value for anything unrecognized.
  const autoplayOverride = resolveAutoplaySetting(query.autoplay, autoplay);
  const supportsSocialFollow = socialEnabled && query.supportsSocialFollow !== 'false';

  const loadingState = (
    <div className={styles.loading}>
      <Loader />
    </div>
  );

  // This is a hack to force a specific body background color for just this page.
  useEffect(() => {
    document.body.classList.add('body-background');
  }, []);

  const offlineState = (
    <OfflineEmbed
      streamName={name}
      subtitle={offlineMessage || summary}
      image="/logo"
      supportsFollows={supportsSocialFollow}
    />
  );

  const onlineState = (
    <div className={styles.onlineContainer}>
      <style jsx global>
        {`
          .body-background {
            background: var(--theme-color-components-video-status-bar-background);
          }
        `}
      </style>
      <StreamPlayer
        source={OWN_STREAM}
        online={online}
        initiallyMuted={initiallyMuted}
        title={streamTitle || name}
        autoplay={autoplayOverride}
      />
      <Statusbar
        className={styles.statusbar}
        online={online}
        lastConnectTime={lastConnectTime}
        lastDisconnectTime={lastDisconnectTime}
        viewerCount={viewerCount}
      />
    </div>
  );

  const getView = () => {
    // Wait for the config too: the player's video.js options (autoplay among
    // them) are init-only, so it must not mount with default config values.
    if (appState.appLoading || !configLoaded) {
      return loadingState;
    }
    if (online) {
      return onlineState;
    }

    return offlineState;
  };

  return (
    <>
      <ClientConfigStore />
      <Theme />
      <div className="video-embed">{getView()}</div>
    </>
  );
};

// The video for other websites: the server's own stream, or with ?channel= that
// of somebody with an account.
export default function VideoEmbed() {
  const { asPath } = useRouter();
  const handle = useEmbedChannel();
  const query = readQuery(asPath);

  if (handle === null) {
    return (
      <div className={styles.loading}>
        <Loader />
      </div>
    );
  }
  if (!handle) return <OwnVideoEmbed query={query} />;
  return (
    <ChannelVideoEmbed
      handle={handle}
      initiallyMuted={query.initiallyMuted === 'true'}
      autoplay={query.autoplay}
    />
  );
}
