import { FC } from 'react';
import { ArrowDown02Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { RollingNumber } from '../../ui/RollingNumber/RollingNumber';
import styles from './ChatContainer.module.scss';

type Props = {
  // Messages that arrived below since the viewer scrolled up.
  unread: number;
  onClick: () => void;
};

export const ScrollToBotBtn: FC<Props> = ({ unread, onClick }) => {
  const { t } = useTranslation();
  const { newMessage, newMessages, jumpToLatest } = Localization.Frontend.Chat;

  return (
    <div className={styles.toBottom} id="scroll-to-chat-bottom">
      <button type="button" className={styles.pill} onClick={onClick}>
        {unread > 0 ? (
          <>
            <RollingNumber value={unread} />
            <span>{t(unread === 1 ? newMessage : newMessages)}</span>
          </>
        ) : (
          <span>{t(jumpToLatest)}</span>
        )}
        <Icon icon={ArrowDown02Icon} size={16} />
      </button>
    </div>
  );
};
