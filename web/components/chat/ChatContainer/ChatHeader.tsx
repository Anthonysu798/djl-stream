import { FC, memo } from 'react';
import { ArrowRightDoubleIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import styles from './ChatContainer.module.scss';

export type ChatHeaderProps = {
  onHide: () => void;
};

// The top of the column beside the video.
export const ChatHeader: FC<ChatHeaderProps> = memo(({ onHide }) => {
  const { t } = useTranslation();
  const label = t(Localization.Frontend.UserMenu.hideChat);
  return (
    <div className={styles.header}>
      <h2 className={styles.title}>{t(Localization.Frontend.Chat.title)}</h2>
      <button
        id="hide-chat-button"
        type="button"
        className={styles.hide}
        aria-label={label}
        title={label}
        onClick={onHide}
      >
        <Icon icon={ArrowRightDoubleIcon} size={18} />
      </button>
    </div>
  );
});
