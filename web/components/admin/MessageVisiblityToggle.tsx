import { FC, useState } from 'react';
import { useTranslation } from 'next-export-i18n';
import { ViewIcon, ViewOffSlashIcon } from '@hugeicons/core-free-icons';
import { MessageType } from '../../types/chat';
import { Localization } from '../../types/localization';
import { isEmptyObject } from '../../utils/format';
import { RowAction, RowActions } from './data/RowActions';
import { useMessageVisibility } from './data/useMessageVisibility';

export type MessageToggleProps = {
  isVisible: boolean;
  message: MessageType;
  setMessage: (message: MessageType) => void;
};

export const MessageVisiblityToggle: FC<MessageToggleProps> = ({
  isVisible,
  message,
  setMessage,
}) => {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);
  const setVisibility = useMessageVisibility((_ids, visible) =>
    setMessage({ ...message, visible }),
  );
  const { Messages } = Localization.Admin;

  if (!message || isEmptyObject(message)) {
    return null;
  }

  const toggle = async () => {
    setBusy(true);
    await setVisibility([message.id], !isVisible);
    setBusy(false);
  };

  return (
    <RowActions pinned={!isVisible}>
      <RowAction
        icon={isVisible ? ViewOffSlashIcon : ViewIcon}
        label={t(isVisible ? Messages.hideOne : Messages.showOne)}
        disabled={busy}
        onClick={toggle}
      />
    </RowActions>
  );
};
