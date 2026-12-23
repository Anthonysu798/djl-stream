import { MenuProps, Dropdown } from 'antd';
import type { MenuRef } from 'antd';
import classnames from 'classnames';

import { useAtom, useAtomValue } from 'jotai';
import {
  cloneElement,
  FC,
  forwardRef,
  ReactElement,
  ReactNode,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from 'react';
import { useHotkeys } from 'react-hotkeys-hook';
import dynamic from 'next/dynamic';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';
import {
  ArrowDown01Icon,
  ArrowShrink02Icon,
  BubbleChatIcon,
  FingerPrintIcon,
  PencilEdit02Icon,
  PictureInPictureOnIcon,
  ViewOffIcon,
} from '@hugeicons/core-free-icons';
import { returnMenuFocus } from '../../../utils/returnMenuFocus';
import { hotkeysPaused } from '../../../utils/hotkeys';
import { useTranslation } from '../../../utils/useTranslation';
import {
  ChatState,
  chatStateAtom,
  chatAuthenticatedAtom,
  currentUserAtom,
  appStateAtom,
} from '../../stores/ClientConfigStore';
import styles from './UserDropdown.module.scss';
import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Icon } from '../../ui/Icon/Icon';
import { Kbd } from '../../arc/kbd/kbd';
import { authorStyle, useAuthorGround } from '../../chat/useAuthorGround';
import { getPendingFediverseAuth } from '../../../utils/fediverseAuthSession';
import { Localization } from '../../../types/localization';

// Lazy loaded components

const Modal = dynamic(() => import('../../ui/Modal/Modal').then(mod => mod.Modal), {
  ssr: false,
});

const NameChangeModal = dynamic(
  () => import('../../modals/NameChangeModal/NameChangeModal').then(mod => mod.NameChangeModal),
  {
    ssr: false,
  },
);

const AuthModal = dynamic(
  () => import('../../modals/AuthModal/AuthModal').then(mod => mod.AuthModal),
  {
    ssr: false,
  },
);

const copy = Localization.Frontend.UserMenu;

export type UserDropdownProps = {
  id: string;
  username?: string;
  hideTitleOnMobile?: boolean;
  showToggleChatOption?: boolean;
};

// The dropdown focuses whatever it renders. Here that is a panel around the
// menu, so the panel hands the focus on to the first item.
const MenuPopup = forwardRef<
  { focus: () => void },
  { menu: ReactElement<any>; children: ReactNode }
>(({ menu, children }, ref) => {
  const menuRef = useRef<MenuRef>(null);
  useImperativeHandle(ref, () => ({ focus: () => menuRef.current?.focus() }));
  return (
    <div className={styles.popup}>
      {children}
      {cloneElement(menu, { className: styles.menu, ref: menuRef })}
    </div>
  );
});

export const UserDropdown: FC<UserDropdownProps> = ({
  id,
  username: defaultUsername = undefined,
  hideTitleOnMobile = false,
  showToggleChatOption: showHideChatOption = true,
}) => {
  const { t } = useTranslation();
  const [showNameChangeModal, setShowNameChangeModal] = useState<boolean>(false);
  const [showAuthModal, setShowAuthModal] = useState<boolean>(false);
  // Latch: once the auth modal has been opened, keep it mounted so in-flight
  // auth state survives close/reopen.
  const [authModalMounted, setAuthModalMounted] = useState<boolean>(false);
  const [chatState, setChatState] = useAtom(chatStateAtom);
  const [popupWindow, setPopupWindow] = useState<Window>(null);
  const appState = useAtomValue(appStateAtom);
  const authenticated = useAtomValue(chatAuthenticatedAtom);
  const currentUser = useAtomValue(currentUserAtom);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const authorGround = useAuthorGround(triggerRef);

  // Reopen the auth modal on load if a fediverse verification was still in
  // progress, so a viewer who reloaded mid-flow (issue #4887) lands back on the
  // code-entry step instead of losing it.
  useEffect(() => {
    if (getPendingFediverseAuth()) {
      setShowAuthModal(true);
    }
  }, []);

  useEffect(() => {
    if (showAuthModal) {
      setAuthModalMounted(true);
    }
  }, [showAuthModal]);

  const toggleChatVisibility = () => {
    // If we don't support the hide chat option then don't do anything.
    if (!showHideChatOption) {
      return;
    }

    setChatState(chatState === ChatState.VISIBLE ? ChatState.HIDDEN : ChatState.VISIBLE);
  };

  // The menu item is gone by the time a dialog closes. Handing focus back to
  // the trigger first gives the dialog somewhere to return it to.
  const returnFocusToTrigger = () => {
    document.getElementById(id)?.focus({ preventScroll: true });
  };

  const closeChangeNameModal = () => {
    setShowNameChangeModal(false);
  };

  const closeChatPopup = () => {
    if (popupWindow) {
      popupWindow.close();
    }
    setPopupWindow(null);
    setChatState(ChatState.VISIBLE);
  };

  const openChatPopup = () => {
    // close popup (if any) to prevent multiple popup windows.
    closeChatPopup();
    const w = window.open('/embed/chat/readwrite', '_blank', 'popup');
    // A popup blocker returns nothing.
    if (!w) return;
    setPopupWindow(w);
    setChatState(ChatState.POPPED_OUT);
  };

  // Put the chat back once its window is gone. The window's own events cannot
  // tell: they stop at its first navigation, and a reload fires them too.
  useEffect(() => {
    if (!popupWindow) return undefined;
    const timer = setInterval(() => {
      if (popupWindow.closed) closeChatPopup();
    }, 500);
    return () => clearInterval(timer);
  }, [popupWindow]);

  const canShowHideChat =
    showHideChatOption &&
    appState.chatAvailable &&
    (chatState === ChatState.HIDDEN || chatState === ChatState.VISIBLE);
  const canShowChatPopup =
    showHideChatOption &&
    appState.chatAvailable &&
    (chatState === ChatState.HIDDEN ||
      chatState === ChatState.VISIBLE ||
      chatState === ChatState.POPPED_OUT);

  useHotkeys(
    'c',
    event => {
      // Chat takes focus as it opens, and must not receive this same key.
      event.preventDefault();
      toggleChatVisibility();
    },
    {
      enableOnContentEditable: false,
      ignoreEventWhen: hotkeysPaused,
      // The player stops key events at its controls, so listen on the way down.
      eventListenerOptions: { capture: true },
    },
    [chatState === ChatState.VISIBLE],
  );

  if (!currentUser) {
    return null;
  }

  const { displayName, displayColor, isModerator } = currentUser;
  const username = defaultUsername || displayName || '';
  const status =
    (isModerator && t(Localization.Frontend.Chat.badgeModerator)) ||
    (authenticated && t(Localization.Frontend.Chat.badgeAuthenticated)) ||
    t(copy.guest);

  const items: MenuProps['items'] = [
    {
      key: 'change-name',
      icon: <Icon icon={PencilEdit02Icon} size={17} />,
      label: t(copy.changeName),
      onClick: () => {
        returnFocusToTrigger();
        setShowNameChangeModal(true);
      },
    },
    {
      key: 'authenticate',
      icon: <Icon icon={FingerPrintIcon} size={17} />,
      label: t(copy.authenticate),
      onClick: () => {
        returnFocusToTrigger();
        setShowAuthModal(true);
      },
    },
  ];
  if (canShowHideChat || canShowChatPopup) {
    items.push({ type: 'divider' });
  }
  if (canShowHideChat)
    items.push({
      key: 'toggle-chat',
      'aria-expanded': chatState === ChatState.VISIBLE,
      // Narrow layouts have no chat column to hide.
      className: styles.chatToggle,
      icon: (
        <Icon icon={chatState === ChatState.VISIBLE ? ViewOffIcon : BubbleChatIcon} size={17} />
      ),
      label: t(chatState === ChatState.VISIBLE ? copy.hideChat : copy.showChat),
      extra: <Kbd keys="c" size="sm" />,
      onClick: toggleChatVisibility,
    } as MenuProps['items'][0]);
  if (canShowChatPopup)
    items.push({
      key: 'popout-chat',
      icon: <Icon icon={popupWindow ? ArrowShrink02Icon : PictureInPictureOnIcon} size={17} />,
      label: t(popupWindow ? copy.putBack : copy.popOut),
      onClick: popupWindow ? closeChatPopup : openChatPopup,
    });

  const avatar = (
    <span className={styles.avatar} aria-hidden="true">
      {username.charAt(0).toUpperCase()}
    </span>
  );
  const identityStyle = { ...authorGround, ...authorStyle(displayColor) };

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="UserDropdown"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <div className={styles.root}>
        {canShowHideChat && chatState === ChatState.HIDDEN && (
          <button
            type="button"
            id="show-chat-button"
            className={classnames(styles.trigger, styles.showChat)}
            onClick={toggleChatVisibility}
          >
            <Icon icon={BubbleChatIcon} size={17} />
            {t(copy.showChat)}
          </button>
        )}
        <Dropdown
          autoFocus
          onOpenChange={returnMenuFocus}
          menu={{ items }}
          trigger={['click']}
          placement="bottomRight"
          // eslint-disable-next-line react/no-unstable-nested-components
          popupRender={menu => (
            <MenuPopup menu={menu as ReactElement<any>}>
              <div className={styles.identity} style={identityStyle}>
                {avatar}
                <div className={styles.identityText}>
                  <div className={styles.identityName}>{username}</div>
                  <div className={styles.status}>{status}</div>
                </div>
              </div>
            </MenuPopup>
          )}
        >
          <button
            ref={triggerRef}
            id={id}
            type="button"
            className={classnames(styles.trigger, hideTitleOnMobile && styles.hideTitleOnMobile)}
            style={identityStyle}
            aria-label={t(copy.menuLabel, { name: username })}
            aria-haspopup="menu"
          >
            {avatar}
            <span className={styles.username}>{username}</span>
            <span className={styles.chevron}>
              <Icon icon={ArrowDown01Icon} size={16} />
            </span>
          </button>
        </Dropdown>
        <Modal
          title={t(Localization.Frontend.NameChangeModal.title)}
          open={showNameChangeModal}
          width="440px"
          handleCancel={closeChangeNameModal}
        >
          <NameChangeModal closeModal={closeChangeNameModal} />
        </Modal>
        {(showAuthModal || authModalMounted) && (
          <AuthModal open={showAuthModal} handleClose={() => setShowAuthModal(false)} />
        )}
      </div>
    </ErrorBoundary>
  );
};
