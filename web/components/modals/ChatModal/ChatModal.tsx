import { FC, useEffect } from 'react';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';

import styles from './ChatModal.module.scss';

import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Modal } from '../../ui/Modal/Modal';
import { ChatContainer } from '../../chat/ChatContainer/ChatContainer';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { CurrentUser } from '../../../interfaces/current-user';
import { UserDropdown } from '../../common/UserDropdown/UserDropdown';

export type ChatModalProps = {
  messages: ChatMessage[];
  currentUser: CurrentUser;
  handleClose: () => void;
  inputEnabled?: boolean;
  inputDisabledPlaceholder?: string;
};

// Phones slide the keyboard over a fixed panel instead of resizing the page,
// so the sheet has to be told how much of it is covered.
function useKeyboardInset() {
  useEffect(() => {
    const viewport = window.visualViewport;
    if (!viewport) return undefined;
    const root = document.documentElement;
    const update = () => {
      // Pinch zoom shrinks the visual viewport too.
      const covered =
        viewport.scale > 1.05 ? 0 : window.innerHeight - viewport.height - viewport.offsetTop;
      root.style.setProperty('--djl-keyboard', `${Math.max(0, Math.round(covered))}px`);
    };
    update();
    viewport.addEventListener('resize', update);
    viewport.addEventListener('scroll', update);
    return () => {
      viewport.removeEventListener('resize', update);
      viewport.removeEventListener('scroll', update);
      root.style.removeProperty('--djl-keyboard');
    };
  }, []);
}

// The dialog only returns focus by itself when it has a mask.
function useFocusReturn() {
  useEffect(() => {
    const opener = document.activeElement as HTMLElement | null;
    return () => {
      setTimeout(() => {
        const lostFocus = !document.activeElement || document.activeElement === document.body;
        if (lostFocus && opener?.isConnected) opener.focus({ preventScroll: true });
      });
    };
  }, []);
}

const ChatSheet: FC<ChatModalProps> = ({
  messages,
  currentUser: { id, displayName, isModerator },
  handleClose,
  inputEnabled = true,
  inputDisabledPlaceholder,
}) => {
  useKeyboardInset();
  useFocusReturn();

  return (
    // No mask: the player above stays visible and usable. The z-index is below
    // the default so dialogs and menus opened from the chat land on top.
    <Modal
      open
      flush
      mask={false}
      zIndex={799}
      title={<UserDropdown id="chat-modal-user-menu" showToggleChatOption={false} />}
      className={styles.root}
      handleCancel={handleClose}
    >
      <ChatContainer
        messages={messages}
        usernameToHighlight={displayName}
        chatUserId={id}
        isModerator={isModerator}
        chatAvailable
        inputEnabled={inputEnabled}
        inputDisabledPlaceholder={inputDisabledPlaceholder}
        focusInput={false}
      />
    </Modal>
  );
};

export const ChatModal: FC<ChatModalProps> = props => {
  const { currentUser } = props;
  if (!currentUser) {
    return null;
  }

  return (
    <ErrorBoundary
      // eslint-disable-next-line react/no-unstable-nested-components
      fallbackRender={({ error, resetErrorBoundary }) => (
        <ComponentError
          componentName="ChatModal"
          message={getErrorMessage(error)}
          retryFunction={resetErrorBoundary}
        />
      )}
    >
      <ChatSheet {...props} />
    </ErrorBoundary>
  );
};
