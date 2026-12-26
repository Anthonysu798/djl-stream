import { FC, memo, useEffect, useRef, useState } from 'react';
import { Clock01Icon } from '@hugeicons/core-free-icons';
import { formatTimeLeft, useTimeLeft } from '../../../utils/chatTimeout';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { ChatNotice } from '../ChatNotice/ChatNotice';
import styles from './ChatTimeoutNotice.module.scss';

const copy = Localization.Frontend.Chat;

export type ChatTimeoutNoticeProps = {
  // When the viewer can write again, or null when they can already.
  endsAt: number | null;
};

// Tells viewers who are timed out how long it still takes. Stays in the page
// without a timeout, so that a screen reader hears when it is over.
const Notice: FC<ChatTimeoutNoticeProps> = ({ endsAt }) => {
  const { t } = useTranslation();
  const left = useTimeLeft(endsAt);
  const wasTimedOut = useRef(false);
  // Said once, not every second.
  const [announcement, setAnnouncement] = useState('');

  useEffect(() => {
    if (endsAt) {
      setAnnouncement(t(copy.timeoutNotice, { time: formatTimeLeft(endsAt - Date.now()) }));
    } else if (wasTimedOut.current) {
      setAnnouncement(t(copy.timeoutOver));
    }
    wasTimedOut.current = !!endsAt;
  }, [endsAt]);

  return (
    <>
      {left > 0 && (
        <ChatNotice icon={Clock01Icon} tone="warning">
          {t(copy.timeoutNotice, { time: formatTimeLeft(left) })}
        </ChatNotice>
      )}
      <span className={styles.unseen} role="status">
        {announcement}
      </span>
    </>
  );
};

export const ChatTimeoutNotice = memo(Notice);
