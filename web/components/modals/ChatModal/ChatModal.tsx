import { FC, useEffect } from 'react';
import { ErrorBoundary, getErrorMessage } from 'react-error-boundary';

import styles from './ChatModal.module.scss';

import { ComponentError } from '../../ui/ComponentError/ComponentError';
import { Modal } from '../../ui/Modal/Modal';
import { ChatContainer } from '../../chat/ChatContainer/ChatContainer';
import { ChatMessage } from '../../../interfaces/chat-message.model';
import { CurrentUser } from '../../../interfaces/current-user';
import { UserDropdown } from '../../common/UserDropdown/UserDropdown';
import { useKeyboardInset } from '../../../utils/useKeyboardInset';

export type ChatModalProps = {
  messages: ChatMessage[];
  currentUser: CurrentUser;
  handleClose: () => void;
  inputEnabled?: boolean;
  inputDisabledPlaceholder?: string;
};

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
