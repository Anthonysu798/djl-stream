/* eslint-disable react/no-unknown-property */
import { useAtomValue } from 'jotai';
import { useEffect } from 'react';
import Head from 'next/head';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useTranslation } from '../../../../utils/useTranslation';
import { ChatContainer } from '../../../../components/chat/ChatContainer/ChatContainer';
import {
  ClientConfigStore,
  currentUserAtom,
  visibleChatMessagesSelector,
  clientConfigStateAtom,
  serverStatusState,
  isChatAvailableSelector,
  chatAuthenticatedAtom,
} from '../../../../components/stores/ClientConfigStore';
import { useSession, useSessionKeeper } from '../../../../components/platform/session';
import Header from '../../../../components/ui/Header/Header';
import { Theme } from '../../../../components/theme/Theme';
import { ComponentError } from '../../../../components/ui/ComponentError/ComponentError';
import { Localization } from '../../../../types/localization';

export default function ReadWriteChatEmbed() {
  const { t } = useTranslation();
  const currentUser = useAtomValue(currentUserAtom);
  const messages = useAtomValue(visibleChatMessagesSelector);
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const clientStatus = useAtomValue(serverStatusState);

  const isChatAvailable = useAtomValue(isChatAvailableSelector);
  const isUserAuthenticated = useAtomValue(chatAuthenticatedAtom);

  const { known, chatAccessToken, refresh } = useSession();

  const { name, chatDisabled, chatRequireAuthentication } = clientConfig;

  // Determine if chat input should be enabled based on authentication requirements.
  // Moderators bypass the authentication requirement.
  const chatInputEnabled = !!(
    isChatAvailable &&
    (!chatRequireAuthentication || isUserAuthenticated || currentUser?.isModerator)
  );
  const getDisabledMessage = () => {
    if (chatDisabled) return Localization.Frontend.chatDisabled;
    if (!isChatAvailable) return Localization.Frontend.chatOffline;
    return Localization.Frontend.Chat.authenticateToChat;
  };
  const { streamTitle, online } = clientStatus;

  const headerText = online ? streamTitle || name : name;

  const pageTitle = name ? t(Localization.Frontend.chatEmbedTitle, { name }) : 'Chat';

  // There is no frame of the site around this window that finds out who is signed
  // in. Signing in opens a tab, so it can have happened whenever somebody comes
  // back.
  useSessionKeeper();
  useEffect(() => {
    const ask = () => {
      if (document.visibilityState === 'visible') refresh();
    };
    document.addEventListener('visibilitychange', ask);
    return () => document.removeEventListener('visibilitychange', ask);
  }, [refresh]);

  // This is a hack to force a specific body background color for just this page.
  useEffect(() => {
    document.body.classList.add('body-background');
  }, []);

  return (
    <div>
      <Head>
        <title>{pageTitle}</title>
      </Head>
      <style jsx global>
        {`
          .body-background {
            background: var(--theme-color-components-chat-background);
          }
          .embed-container {
            display: flex;
            flex-direction: column;
            height: 100vh;
            height: 100dvh;
            overflow: hidden;
          }
          .embed-chat {
            flex: 1;
            min-height: 0;
            margin: 0;
          }
        `}
      </style>
      <ErrorBoundary
        // eslint-disable-next-line react/no-unstable-nested-components
        fallbackRender={({ error }) => (
          <ComponentError componentName="ReadWriteChatEmbed" message={getErrorMessage(error)} />
        )}
      >
        <div className="embed-container">
          <ClientConfigStore session={known ? { chatAccessToken } : null} />
          <Theme />
          <Header name={headerText} chatAvailable chatDisabled={chatDisabled} />
          {currentUser && (
            <div className="embed-chat">
              <ChatContainer
                messages={messages}
                usernameToHighlight={currentUser.displayName}
                chatUserId={currentUser.id}
                isModerator={currentUser.isModerator}
                showInput
                height="100%"
                chatAvailable={isChatAvailable}
                inputEnabled={chatInputEnabled}
                inputDisabledPlaceholder={t(getDisabledMessage())}
              />
            </div>
          )}
        </div>
      </ErrorBoundary>
    </div>
  );
}
