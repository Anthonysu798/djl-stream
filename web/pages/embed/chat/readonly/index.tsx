import { useAtomValue } from 'jotai';
import { FC } from 'react';
import Head from 'next/head';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import { useTranslation } from '../../../../utils/useTranslation';
import { ChatContainer } from '../../../../components/chat/ChatContainer/ChatContainer';
import {
  ClientConfigStore,
  currentUserAtom,
  visibleChatMessagesSelector,
  clientConfigStateAtom,
  isChatAvailableSelector,
} from '../../../../components/stores/ClientConfigStore';
import { ChannelChatEmbed } from '../../../../components/platform/channel/ChannelChatEmbed';
import { useEmbedChannel } from '../../../../components/platform/channel/useEmbedChannel';
import { Theme } from '../../../../components/theme/Theme';
import { ComponentError } from '../../../../components/ui/ComponentError/ComponentError';
import { Localization } from '../../../../types/localization';

// The chat of the server's own stream.
const OwnChatEmbed: FC = () => {
  const currentUser = useAtomValue(currentUserAtom);
  const messages = useAtomValue(visibleChatMessagesSelector);
  const clientConfig = useAtomValue(clientConfigStateAtom);
  const isChatAvailable = useAtomValue(isChatAvailableSelector);

  const { name } = clientConfig;
  const { t } = useTranslation();

  const pageTitle = name ? t(Localization.Frontend.chatEmbedTitle, { name }) : 'Chat';

  return (
    <div>
      <Head>
        <title>{pageTitle}</title>
      </Head>
      <ErrorBoundary
        // eslint-disable-next-line react/no-unstable-nested-components
        fallbackRender={({ error }) => (
          <ComponentError componentName="ReadOnlyChatEmbed" message={getErrorMessage(error)} />
        )}
      >
        <ClientConfigStore />
        <Theme />
        {currentUser && (
          <ChatContainer
            messages={messages}
            usernameToHighlight={currentUser.displayName}
            chatUserId={currentUser.id}
            isModerator={false}
            showInput={false}
            height="100vh"
            chatAvailable={isChatAvailable}
            readonly
          />
        )}
      </ErrorBoundary>
    </div>
  );
};

// The chat to read along: of the server's own stream, or with ?channel= that of
// somebody with an account.
export default function ReadOnlyChatEmbed() {
  const handle = useEmbedChannel();
  if (handle === null) return null;
  return handle ? <ChannelChatEmbed handle={handle} /> : <OwnChatEmbed />;
}
