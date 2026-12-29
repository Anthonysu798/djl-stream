import {
  FC,
  KeyboardEvent,
  RefObject,
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
} from 'react';
import dynamic from 'next/dynamic';
import { useHotkeys } from 'react-hotkeys-hook';
import { ArrowLeftDoubleIcon } from '@hugeicons/core-free-icons';
import { PlatformApiError } from '../../../services/platform-api';
import { Localization, LocalizationKey } from '../../../types/localization';
import { hotkeysPaused } from '../../../utils/hotkeys';
import { getLocalStorage, setLocalStorage } from '../../../utils/localStorage';
import { useKeyboardInset } from '../../../utils/useKeyboardInset';
import { useMediaQuery } from '../../../utils/useMediaQuery';
import { useTranslation } from '../../../utils/useTranslation';
import type { Playback } from '../../video/StreamPlayer/StreamPlayer';
import { Button } from '../Button/Button';
import { LoadFailed, Notice } from '../discover/Notice/Notice';
import { PageHead } from '../info/PageHead';
import { useSession } from '../session';
import { SiteFooter } from '../Shell/SiteFooter';
import { AboutPanel } from './AboutPanel';
import { ChannelIdentity } from './ChannelIdentity';
import { ChannelStage } from './ChannelStage';
import { LiveElsewhere } from './LiveElsewhere';
import { OfflineStage } from './OfflineStage';
import { PastStreams } from './PastStreams';
import { useChannel } from './useChannel';
import { useFollow } from './useFollow';
import { useWatching } from './useWatching';
import styles from './ChannelView.module.scss';

const { Channel, Shell } = Localization.Platform;
const { Chat, Page, UserMenu } = Localization.Frontend;

const CHAT_HIDDEN_KEY = 'djl-chat-hidden';
// Kept by ChatContainer.
const CHAT_WIDTH_KEY = 'djl-chat-width';

// Keeps the place of the chat until it is there, or the video would jump.
const ChatSpace: FC = () => {
  const width = Number(getLocalStorage(CHAT_WIDTH_KEY)) || undefined;
  return <div className={styles.space} style={{ width }} />;
};

const ChannelChat = dynamic(() => import('./ChannelChat').then(mod => mod.ChannelChat), {
  ssr: false,
  loading: ChatSpace,
});

// Says how wide the chat is, which people can change, so that the messages about
// what was done appear beside it.
const useChatRoom = (chat: RefObject<HTMLElement>, isShown: boolean) => {
  useEffect(() => {
    if (!isShown) return undefined;
    const { style } = document.documentElement;
    const observer = new ResizeObserver(() => {
      style.setProperty('--chat-room', `${chat.current?.offsetWidth ?? 0}px`);
    });
    observer.observe(chat.current);
    return () => {
      observer.disconnect();
      style.removeProperty('--chat-room');
    };
  }, [chat, isShown]);
};

// The same as in _stacked.scss.
const STACKED = '(width <= 600px), (width <= 900px) and (orientation: portrait)';

// A phone on its side: the chat is beside the video, and little is left for the
// row about the channel.
const NARROW = '(width <= 900px)';

type Tab = 'chat' | 'about' | 'past';

const TAB_LABELS: Record<Tab, LocalizationKey> = {
  chat: Chat.title,
  about: Page.about,
  past: Channel.pastStreams,
};

type TabsProps = {
  id: string;
  tabs: Tab[];
  value: Tab;
  onChange: (tab: Tab) => void;
};

const Tabs: FC<TabsProps> = ({ id, tabs, value, onChange }) => {
  const { t } = useTranslation();

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const isMirrored = getComputedStyle(event.currentTarget).direction === 'rtl';
    const forward = isMirrored ? 'ArrowLeft' : 'ArrowRight';
    const back = isMirrored ? 'ArrowRight' : 'ArrowLeft';
    const at = tabs.indexOf(value);
    const next = {
      [forward]: tabs[(at + 1) % tabs.length],
      [back]: tabs[(at + tabs.length - 1) % tabs.length],
      Home: tabs[0],
      End: tabs[tabs.length - 1],
    }[event.key];
    if (!next) return;
    event.preventDefault();
    onChange(next);
    document.getElementById(`${id}-${next}`)?.focus();
  };

  return (
    <div
      className={styles.tabs}
      role="tablist"
      tabIndex={-1}
      aria-label={t(Channel.sections)}
      onKeyDown={onKeyDown}
    >
      {tabs.map(tab => (
        <button
          key={tab}
          type="button"
          role="tab"
          id={`${id}-${tab}`}
          aria-selected={tab === value}
          aria-controls={`${id}-panel-${tab}`}
          tabIndex={tab === value ? 0 : -1}
          onClick={() => onChange(tab)}
        >
          {t(TAB_LABELS[tab])}
        </button>
      ))}
    </div>
  );
};

// Tells screen readers when the stream begins or ends while somebody is here.
const LiveNews: FC<{ name: string; isLive: boolean }> = ({ name, isLive }) => {
  const { t } = useTranslation();
  const before = useRef(isLive);
  const [hasChanged, setHasChanged] = useState(false);
  useEffect(() => {
    if (before.current !== isLive) setHasChanged(true);
    before.current = isLive;
  }, [isLive]);
  return (
    <p role="status" className="visually-hidden">
      {hasChanged && t(isLive ? Channel.isLiveNow : Channel.offlineTitle, { name })}
    </p>
  );
};

// What the page looks like before the server has answered.
export const ChannelSkeleton: FC = () => (
  <div className={styles.page} aria-busy="true">
    <div className={styles.column}>
      <div className={styles.screen} />
      <div className={styles.waiting}>
        <span />
        <span />
        <span />
      </div>
    </div>
    <div className={styles.side} />
  </div>
);

// The page of a channel that belongs to an account.
export const ChannelView: FC<{ handle: string }> = ({ handle }) => {
  const { t } = useTranslation();
  const { account, known } = useSession();
  const { page, error, reload, setViewer, setViewers, setIsStalled } = useChannel(
    handle,
    account?.id,
  );
  const follow = useFollow(handle, page?.viewer.isFollowing ?? false, setViewer);
  const [playback, setPlayback] = useState<Playback>({ playing: false, audible: false });
  const isStacked = useMediaQuery(STACKED);
  const isNarrow = useMediaQuery(NARROW);
  const [chosenTab, setChosenTab] = useState<Tab>();
  const [isChatHidden, setIsChatHidden] = useState(false);
  const isTyping = useKeyboardInset();
  const id = useId();
  const side = useRef<HTMLDivElement>(null);
  const hasChat = isStacked || !isChatHidden;

  useChatRoom(side, !!page && hasChat);
  useWatching(
    handle,
    !!page && (page.channel.isLive || playback.playing),
    playback.audible,
    setViewers,
  );

  // Not known while the page is exported.
  useEffect(() => setIsChatHidden(getLocalStorage(CHAT_HIDDEN_KEY) === '1'), []);

  const showChat = useCallback((shows: boolean) => {
    setIsChatHidden(!shows);
    setLocalStorage(CHAT_HIDDEN_KEY, shows ? '' : '1');
  }, []);

  useHotkeys(
    'c',
    event => {
      event.preventDefault();
      showChat(isChatHidden);
    },
    {
      enabled: !isStacked,
      enableOnContentEditable: false,
      ignoreEventWhen: hotkeysPaused,
      // The player stops key events at its controls, so listen on the way down.
      eventListenerOptions: { capture: true },
    },
    [isChatHidden, showChat],
  );

  if (!page) {
    if (error instanceof PlatformApiError && error.status === 404) {
      return (
        <div className={styles.nothing}>
          <PageHead title={handle} isPrivate />
          <Notice
            as="h1"
            title={t(Channel.missingTitle, { name: handle })}
            actions={<Button href="/browse">{t(Shell.browse)}</Button>}
          >
            {t(Channel.missingText)}
          </Notice>
        </div>
      );
    }
    return error ? (
      <div className={styles.nothing}>
        <LoadFailed error={error} retry={reload} />
      </div>
    ) : (
      <ChannelSkeleton />
    );
  }

  const { channel } = page;
  const tabs: Tab[] = isStacked ? ['chat', 'about', 'past'] : ['about', 'past'];
  const tab = tabs.includes(chosenTab) ? chosenTab : tabs[0];

  return (
    <div className={styles.page} data-typing={(isStacked && isTyping) || undefined}>
      <PageHead
        title={channel.name}
        description={channel.title || page.bio}
        image={channel.thumbnailUrl ?? channel.avatarUrl}
      />
      <LiveNews name={channel.name} isLive={channel.isLive} />
      <div className={styles.column}>
        <div className={styles.stage}>
          <ChannelStage
            page={page}
            onPlayback={setPlayback}
            onStalled={setIsStalled}
            offline={<OfflineStage page={page} />}
          />
          {!isStacked && isChatHidden && (
            <Button
              id="show-chat-button"
              size="small"
              icon={ArrowLeftDoubleIcon}
              className={styles.showChat}
              onClick={() => {
                showChat(true);
                // This button is gone. The one that hides the chat again is at its top.
                setTimeout(() => document.getElementById('hide-chat-button')?.focus());
              }}
            >
              {t(UserMenu.showChat)}
            </Button>
          )}
        </div>
        <ChannelIdentity page={page} follow={follow} compact={isStacked || isNarrow} />
        <Tabs id={id} tabs={tabs} value={tab} onChange={setChosenTab} />
        {tab !== 'chat' && (
          <div
            className={styles.panel}
            role="tabpanel"
            id={`${id}-panel-${tab}`}
            aria-labelledby={`${id}-${tab}`}
          >
            {tab === 'about' ? (
              <AboutPanel page={page} />
            ) : (
              <PastStreams name={channel.name} broadcasts={page.broadcasts} />
            )}
          </div>
        )}
        <div className={styles.footer}>
          {!channel.isLive && !isStacked && <LiveElsewhere handle={channel.handle} />}
          <SiteFooter />
        </div>
      </div>
      {hasChat && (
        <div
          ref={side}
          className={styles.side}
          data-away={(isStacked && tab !== 'chat') || undefined}
          role={isStacked ? 'tabpanel' : 'complementary'}
          id={`${id}-panel-chat`}
          aria-label={t(Chat.title)}
        >
          {known ? (
            <ChannelChat
              channel={channel}
              follow={follow}
              desktop={!isStacked}
              onHide={() => {
                showChat(false);
                // The button that brings it back takes the focus.
                setTimeout(() => document.getElementById('show-chat-button')?.focus());
              }}
            />
          ) : (
            <ChatSpace />
          )}
        </div>
      )}
    </div>
  );
};
