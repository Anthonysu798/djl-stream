import { FC, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Provider, useAtomValue, useSetAtom } from 'jotai';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { ChannelCard } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { formatTimeLeft } from '../../../utils/chatTimeout';
import { useTranslation } from '../../../utils/useTranslation';
import { ChatContainer } from '../../chat/ChatContainer/ChatContainer';
import { currentUserAtom, visibleChatMessagesSelector } from '../../stores/chatAtoms';
import { UiTheme, uiThemeAtom, useUiTheme } from '../../theme/uiTheme';
import { withNext } from '../account/nextPath';
import { Button } from '../Button/Button';
import { useSession } from '../session';
import { ChannelMessageMenu, ModerationContext } from './ChannelMessageMenu';
import { ChatStanding } from './ChatStanding';
import { ReportDialog } from './ReportDialog';
import { useChannelChat } from './useChannelChat';
import { Follow } from './useFollow';
import styles from './ChannelChat.module.scss';

const { Chat } = Localization.Frontend;

// The most characters that the server takes, see maxChannelMessageLength in
// services/chat.
const LONGEST_MESSAGE = 500;

export type ChannelChatProps = {
  channel: Pick<ChannelCard, 'id' | 'handle'>;
  // Left out where people only read, as in an embed.
  follow?: Follow;
  // The column beside the video, which can be resized and put away.
  desktop?: boolean;
  onHide?: () => void;
};

type RoomProps = ChannelChatProps & {
  username: string | undefined;
  accessToken: string | undefined;
  theme: UiTheme;
  onSignedOut: () => void;
  onReport: (message: ChatMessage) => void;
};

const Room: FC<RoomProps> = ({
  channel,
  follow,
  desktop,
  onHide,
  username,
  accessToken,
  theme,
  onSignedOut,
  onReport,
}) => {
  const { t } = useTranslation();
  const { id: channelId, handle } = channel;
  const messages = useAtomValue(visibleChatMessagesSelector);
  const currentUser = useAtomValue(currentUserAtom);
  const setTheme = useSetAtom(uiThemeAtom);
  const chat = useChannelChat({ handle, channelId, accessToken, username, onSignedOut });
  const { room, refusal, waitUntil, returned, onSend, onEdit } = chat;

  // What is read out to somebody who does not see the bar above the field.
  const [announcement, setAnnouncement] = useState<{ text: string }>();
  const onAnnounce = useCallback((text: string) => setAnnouncement({ text }), []);
  const saidWait = useRef<number | null>(null);
  const onHeld = useCallback(() => {
    if (saidWait.current === waitUntil) return;
    saidWait.current = waitUntil;
    const time = formatTimeLeft(Math.max(0, waitUntil - Date.now()));
    onAnnounce(t(Localization.Platform.Channel.slowWait, { time }));
  }, [waitUntil, t]);

  // The colors of names depend on it, and this store does not know the page's.
  useEffect(() => setTheme(theme), [theme]);

  const isReadonly = !follow;
  const role = isReadonly ? undefined : room?.role;
  const userId = currentUser?.id;
  const moderation = useMemo(
    () => ({ handle, role, userId, onReport }),
    [handle, role, userId, onReport],
  );

  return (
    <ModerationContext.Provider value={moderation}>
      <ChatContainer
        messages={messages}
        usernameToHighlight={username ?? ''}
        chatUserId={userId ?? ''}
        isModerator={!!role}
        chatAvailable
        height="auto"
        desktop={desktop}
        readonly={isReadonly}
        showInput={!isReadonly}
        focusInput={false}
        inputEnabled={!!room?.canChat}
        inputDisabledPlaceholder={
          room ? t(Localization.Platform.Channel.cannotWrite) : t(Chat.connecting)
        }
        notice={
          !isReadonly &&
          room && (
            <ChatStanding
              handle={handle}
              room={room}
              refusal={refusal}
              waitUntil={waitUntil}
              follow={follow}
              isGuest={!username}
              onAnnounce={onAnnounce}
            />
          )
        }
        insteadOfField={
          !isReadonly &&
          !username && (
            <div className={styles.guest}>
              <Button block href={withNext('/signin', `/${handle}`)}>
                {t(Chat.authenticateToChat)}
              </Button>
            </div>
          )
        }
        field={{
          characterLimit: LONGEST_MESSAGE,
          onHold: waitUntil !== null,
          onHeld,
          returned,
          onSend,
          onEdit,
        }}
        messageMenu={ChannelMessageMenu}
        canReport={!isReadonly}
        onHide={onHide}
        announcement={announcement}
      />
    </ModerationContext.Provider>
  );
};

// The chat of a channel. Everything it knows is in a store of its own, which is
// gone with the channel: no message, person or connection gets into the next.
export const ChannelChat: FC<ChannelChatProps> = props => {
  const { channel } = props;
  const { account, chatAccessToken, refresh } = useSession();
  const [theme] = useUiTheme();
  // The dialog is not in the menu of the message, which goes away when a moderator
  // hides it, and not in that store, which does not know who is signed in.
  const [reported, setReported] = useState<ChatMessage>();
  const [isReporting, setIsReporting] = useState(false);
  const onReport = useCallback((message: ChatMessage) => {
    setReported(message);
    setIsReporting(true);
  }, []);
  return (
    <>
      <Provider key={channel.id}>
        <Room
          {...props}
          username={account?.username}
          accessToken={chatAccessToken}
          theme={theme}
          onSignedOut={refresh}
          onReport={onReport}
        />
      </Provider>
      {reported && (
        <ReportDialog
          handle={channel.handle}
          name={reported.user.displayName}
          message={reported}
          open={isReporting}
          onClose={() => setIsReporting(false)}
        />
      )}
    </>
  );
};
