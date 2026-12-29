import { useAtom, useAtomValue } from 'jotai';
import { Message01Icon } from '@hugeicons/core-free-icons';
import { FC, useEffect, useMemo, useState } from 'react';
import dynamic from 'next/dynamic';
import classnames from 'classnames';
import { useTranslation } from '../../../utils/i18n';
import ActionButtons from './ActionButtons';
import { LOCAL_STORAGE_KEYS, getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { canPushNotificationsBeSupported } from '../../../utils/browserPushNotifications';
import { messageText } from '../../../utils/messageText';
import { Localization } from '../../../types/localization';

import {
  clientConfigStateAtom,
  currentUserAtom,
  ChatState,
  chatStateAtom,
  appStateAtom,
  isOnlineSelector,
  isMobileAtom,
  serverStatusState,
  isChatAvailableSelector,
  visibleChatMessagesSelector,
  chatAuthenticatedAtom,
  isClientConfigLoadedAtom,
} from '../../stores/ClientConfigStore';

import styles from './Content.module.scss';
import { Icon } from '../Icon/Icon';
import { Loader } from '../Loader/Loader';
import { OfflineBanner } from '../OfflineBanner/OfflineBanner';
import { OfflineRecommendation } from '../OfflineRecommendation/OfflineRecommendation';
import { Statusbar } from '../Statusbar/Statusbar';
import { DotField } from '../DotField/DotField';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { ExternalAction } from '../../../interfaces/external-action';
import { Modal } from '../Modal/Modal';
import { DesktopContent } from './DesktopContent';
import { MobileContent } from './MobileContent';
import { Footer } from '../Footer/Footer';
import { ChatMenu } from '../ChatMenu/ChatMenu';
import { useFederatedServers } from '../../../hooks/useFederatedServers';
import { MessageType } from '../../../interfaces/socket-events';

// Lazy loaded components
const ChatContainer = dynamic(
  () => import('../../chat/ChatContainer/ChatContainer').then(mod => mod.ChatContainer),
  {
    ssr: false,
  },
);

// The follow modal renders its own antd v6 modal shell (the first surface
// migrated to v6), so it mounts nothing until opened; no loading skeleton.
const FollowModal = dynamic(
  () => import('../../modals/FollowModal/FollowModal').then(mod => mod.FollowModal),
  {
    ssr: false,
  },
);

// The notify modal renders its own antd v6 modal shell; it mounts nothing
// until opened, so no loading skeleton.
const BrowserNotifyModal = dynamic(
  () =>
    import('../../modals/BrowserNotifyModal/BrowserNotifyModal').then(
      mod => mod.BrowserNotifyModal,
    ),
  {
    ssr: false,
  },
);

const StreamPlayer = dynamic(
  () => import('../../video/StreamPlayer/StreamPlayer').then(mod => mod.StreamPlayer),
  {
    ssr: false,
    loading: () => <div className={styles.stagePlaceholder} />,
  },
);

const ChatModal = dynamic(
  () => import('../../modals/ChatModal/ChatModal').then(mod => mod.ChatModal),
  {
    ssr: false,
  },
);

const ExternalModal = ({ externalActionToDisplay, setExternalActionToDisplay }) => {
  const { title, description, url, html } = externalActionToDisplay;
  return (
    <Modal
      title={description || title}
      url={url}
      open={!!externalActionToDisplay}
      height="80vh"
      handleCancel={() => setExternalActionToDisplay(null)}
    >
      {html ? (
        <div
          // eslint-disable-next-line react/no-danger
          dangerouslySetInnerHTML={{ __html: html }}
          style={{
            height: '100%',
            width: '100%',
            overflow: 'auto',
          }}
        />
      ) : null}
    </Modal>
  );
};

export const Content: FC = () => {
  const { t } = useTranslation();
  const appState = useAtomValue(appStateAtom);
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const chatState = useAtomValue(chatStateAtom);
  const currentUser = useAtomValue(currentUserAtom);
  const serverStatus = useAtomValue(serverStatusState);
  const [isMobile, setIsMobile] = useAtom(isMobileAtom);
  const messages = useAtomValue(visibleChatMessagesSelector);
  const online = useAtomValue(isOnlineSelector);
  const configLoaded = useAtomValue(isClientConfigLoadedAtom);
  const isChatAvailable = useAtomValue(isChatAvailableSelector);
  const isUserAuthenticated = useAtomValue(chatAuthenticatedAtom);

  const { viewerCount, lastConnectTime, lastDisconnectTime, streamTitle } = serverStatus;
  const {
    extraPageContent,
    name,
    summary,
    socialHandles,
    tags,
    externalActions,
    offlineMessage,
    chatDisabled,
    chatRequireAuthentication,
    federation,
    notifications,
    pluginTabs,
    autoplay,
  } = clientConfig;
  const [showNotifyReminder, setShowNotifyReminder] = useState(false);
  const [showNotifyModal, setShowNotifyModal] = useState(false);
  const [showFollowModal, setShowFollowModal] = useState(false);
  const { account: fediverseAccount, enabled: fediverseEnabled, hideFollowersTab } = federation;
  const { browser: browserNotifications } = notifications;
  const { enabled: browserNotificationsEnabled } = browserNotifications;
  const { online: isStreamLive } = serverStatus;
  const [externalActionToDisplay, setExternalActionToDisplay] = useState<ExternalAction>(null);
  const [currentBrowserWindowUrl, setCurrentBrowserWindowUrl] = useState('');

  const [supportsBrowserNotifications, setSupportsBrowserNotifications] = useState(false);
  const supportFediverseFeatures = fediverseEnabled;
  // The Followers tab can be hidden independently of the rest of the
  // social features: federation stays on (follow button, go-live posts,
  // engagement) but the public followers list is not shown.
  const showFollowersTab = fediverseEnabled && !hideFollowersTab;
  const { servers: federatedServers } = useFederatedServers();
  const recommendedServer = federatedServers.find(server => server.isOnline);

  const [showChatModal, setShowChatModal] = useState(false);

  const externalActionSelected = (action: ExternalAction) => {
    const { openExternally, url } = action;

    if (url) {
      // Plugin-contributed actions can use root-relative URLs (e.g.
      // "/plugins/<name>/") that the host validates and rewrites. Pass
      // window.location.origin as the base so URL() accepts both
      // absolute external URLs and same-origin plugin paths.
      const updatedUrl = new URL(url, window.location.origin);
      updatedUrl.searchParams.append('instance', currentBrowserWindowUrl);

      if (currentUser) {
        const { id, displayName } = currentUser;

        // Append url, username and userId to params so the link knows where we
        // came from and who we are. Display names are not unique, so userId
        // gives external actions a stable identifier for the chat user.
        updatedUrl.searchParams.append('username', displayName);
        updatedUrl.searchParams.append('userId', id);
      }
      const fullUrl = updatedUrl.toString();
      // Overwrite URL with the updated one that includes the params.
      const updatedAction = {
        ...action,
        url: fullUrl,
      };

      // apply openExternally only if we don't have an HTML embed
      if (openExternally) {
        window.open(fullUrl, '_blank');
      } else {
        setExternalActionToDisplay(updatedAction);
      }
    } else {
      setExternalActionToDisplay(action);
    }
  };

  const incrementVisitCounter = () => {
    let visits = parseInt(getLocalStorage(LOCAL_STORAGE_KEYS.userVisitCount), 10);
    if (Number.isNaN(visits)) {
      visits = 0;
    }

    setLocalStorage(LOCAL_STORAGE_KEYS.userVisitCount, visits + 1);

    if (visits > 2 && !getLocalStorage(LOCAL_STORAGE_KEYS.hasDisplayedNotificationModal)) {
      setShowNotifyReminder(true);
    }
  };

  const disableNotifyReminderPopup = () => {
    setShowNotifyModal(false);
    setShowNotifyReminder(false);
    setLocalStorage(LOCAL_STORAGE_KEYS.hasDisplayedNotificationModal, true);
  };

  const checkIfMobile = () => {
    const w = window.innerWidth;
    if (isMobile === undefined) {
      if (w <= 768) setIsMobile(true);
      else setIsMobile(false);
    }
    if (!isMobile && w <= 768) setIsMobile(true);
    if (isMobile && w > 768) setIsMobile(false);
  };

  useEffect(() => {
    incrementVisitCounter();
    checkIfMobile();
    window.addEventListener('resize', checkIfMobile);
    return () => {
      window.removeEventListener('resize', checkIfMobile);
    };
  }, []);

  useEffect(() => {
    // isPushNotificationSupported relies on `navigator` so that needs to be
    // fired from this useEffect.
    setSupportsBrowserNotifications(
      canPushNotificationsBeSupported() && browserNotificationsEnabled,
    );
  }, [browserNotificationsEnabled]);

  useEffect(() => {
    setCurrentBrowserWindowUrl(window.location.href);
  }, []);

  const showChat = isChatAvailable && !chatDisabled && chatState === ChatState.VISIBLE;
  // Somebody who brings the chat back wants to write. On arrival nobody has asked
  // for it, and it would take the keys that control the video.
  const [wasHidden, setWasHidden] = useState(false);
  if (chatState !== ChatState.VISIBLE && !wasHidden) setWasHidden(true);

  // Determine if chat input should be enabled based on authentication requirements.
  // Moderators bypass the authentication requirement.
  const chatInputEnabled = !!(
    isChatAvailable &&
    (!chatRequireAuthentication || isUserAuthenticated || currentUser?.isModerator)
  );
  const chatInputDisabledMessage = chatRequireAuthentication
    ? t(Localization.Frontend.Chat.authenticateToChat)
    : t(Localization.Frontend.chatDisabled);

  // The mobile chat bar quotes the latest message, so the conversation is
  // visible before the chat is opened.
  const latestMessage = messages?.findLast(message => message.type === MessageType.CHAT);
  const latestHtml = (latestMessage as ChatMessage)?.body;
  const latestBody = useMemo(() => messageText(latestHtml), [latestHtml]);

  const showPlayer = online && configLoaded;
  const showOffline = !online && !appState.appLoading;

  const actionButtons = (
    <ActionButtons
      supportFediverseFeatures={supportFediverseFeatures}
      supportsBrowserNotifications={supportsBrowserNotifications}
      showNotifyReminder={showNotifyReminder}
      setShowNotifyModal={setShowNotifyModal}
      disableNotifyReminderPopup={disableNotifyReminderPopup}
      externalActions={externalActions || []}
      setShowFollowModal={setShowFollowModal}
      externalActionSelected={externalActionSelected}
      expanded={showOffline}
      name={name}
    />
  );

  return (
    <div className={styles.main}>
      <div className={styles.mainColumn}>
        <div
          className={classnames(
            styles.stage,
            showPlayer && styles.onAir,
            !showChat && styles.withoutChat,
          )}
        >
          {!showPlayer && !showOffline && (
            <div className={styles.stagePlaceholder}>
              <Loader>{t(Localization.Frontend.Page.connecting)}</Loader>
            </div>
          )}
          {showPlayer && (
            <StreamPlayer
              source="/hls/stream.m3u8"
              online={online}
              title={streamTitle || name}
              autoplay={autoplay}
              className={styles.topSectionElement}
            />
          )}
          {showOffline && (
            <div id="offline-message" className={styles.offlineSection}>
              <DotField origin="center" />
              <div
                className={classnames(styles.offlineLayout, {
                  [styles.offlineRecommendationLayout]: !!recommendedServer,
                })}
              >
                <OfflineBanner
                  showsHeader={false}
                  streamName={name}
                  customText={offlineMessage}
                  notificationsEnabled={supportsBrowserNotifications}
                  fediverseAccount={fediverseAccount}
                  lastLive={lastDisconnectTime}
                  onNotifyClick={() => setShowNotifyModal(true)}
                  onFollowClick={() => setShowFollowModal(true)}
                  actions={actionButtons}
                />
                {recommendedServer && (
                  <OfflineRecommendation localStreamName={name} server={recommendedServer} />
                )}
              </div>
            </div>
          )}
        </div>

        <div className={styles.streamHeading}>
          <div className={styles.identity}>
            <div id="header-logo" className={styles.logo} data-live={isStreamLive || undefined}>
              <img src="/logo" alt="" width={44} height={44} />
            </div>
            <h1 id="global-header-text">{name}</h1>
          </div>
          <div className={styles.headingEnd}>
            {isStreamLive && !showOffline && actionButtons}
            <ChatMenu
              id="user-menu"
              chatAvailable={isChatAvailable}
              chatDisabled={chatDisabled}
              showToggleChatOption={!isMobile}
            />
          </div>
          {isStreamLive && (
            <div className={styles.streamHeadingText}>
              {streamTitle && <h2 className={styles.streamTitle}>{streamTitle}</h2>}
              <Statusbar
                className={styles.statusbar}
                online={online}
                lastConnectTime={lastConnectTime}
                lastDisconnectTime={lastDisconnectTime}
                viewerCount={viewerCount}
              />
            </div>
          )}
        </div>

        {showNotifyModal && (
          <BrowserNotifyModal
            open={showNotifyModal}
            handleClose={() => disableNotifyReminderPopup()}
          />
        )}
        <div className={styles.lowerSection}>
          {isMobile ? (
            <MobileContent
              name={name}
              summary={summary}
              tags={tags}
              socialHandles={socialHandles}
              extraPageContent={extraPageContent}
              pluginTabs={pluginTabs}
              setShowFollowModal={setShowFollowModal}
              showFollowersTab={showFollowersTab}
              federatedServers={federatedServers}
            />
          ) : (
            <DesktopContent
              name={name}
              summary={summary}
              tags={tags}
              socialHandles={socialHandles}
              extraPageContent={extraPageContent}
              pluginTabs={pluginTabs}
              setShowFollowModal={setShowFollowModal}
              showFollowersTab={showFollowersTab}
              federatedServers={federatedServers}
            />
          )}
        </div>
        <Footer />
      </div>
      {showChat && !isMobile && currentUser && (
        <ChatContainer
          messages={messages}
          usernameToHighlight={currentUser.displayName}
          chatUserId={currentUser.id}
          isModerator={currentUser.isModerator}
          chatAvailable={isChatAvailable}
          showInput={!!currentUser}
          inputEnabled={chatInputEnabled}
          inputDisabledPlaceholder={chatInputDisabledMessage}
          focusInput={wasHidden}
          desktop
        />
      )}
      {externalActionToDisplay && (
        <ExternalModal
          externalActionToDisplay={externalActionToDisplay}
          setExternalActionToDisplay={setExternalActionToDisplay}
        />
      )}
      {showFollowModal && (
        <FollowModal
          open={showFollowModal}
          account={fediverseAccount}
          name={name}
          handleClose={() => setShowFollowModal(false)}
        />
      )}
      {isMobile && showChatModal && chatState === ChatState.VISIBLE && (
        <ChatModal
          messages={messages}
          currentUser={currentUser}
          handleClose={() => setShowChatModal(false)}
          inputEnabled={chatInputEnabled}
          inputDisabledPlaceholder={chatInputDisabledMessage}
        />
      )}
      {isMobile && isChatAvailable && !chatDisabled && (
        <button
          type="button"
          id="mobile-chat-button"
          onClick={() => setShowChatModal(true)}
          className={styles.mobileChatBar}
          aria-label={t(Localization.Frontend.Page.openChat)}
        >
          <Icon icon={Message01Icon} size={20} />
          <span className={styles.mobileChatPreview} key={latestMessage?.id}>
            {latestBody ? (
              <>
                <strong>{(latestMessage as ChatMessage).user?.displayName}</strong> {latestBody}
              </>
            ) : (
              t(Localization.Frontend.Page.joinChat)
            )}
          </span>
        </button>
      )}
    </div>
  );
};
