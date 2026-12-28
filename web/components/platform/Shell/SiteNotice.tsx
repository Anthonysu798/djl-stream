import { FC, useEffect, useRef, useState } from 'react';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { SiteNotice as SiteNoticeText } from '../../../interfaces/platform';
import { Localization } from '../../../types/localization';
import { getLocalStorage, LOCAL_STORAGE_KEYS, setLocalStorage } from '../../../utils/localStorage';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../../ui/Icon/Icon';
import styles from './SiteNotice.module.scss';

export type SiteNoticeProps = {
  notice: SiteNoticeText | undefined;
};

// What the operator has to tell everybody. A browser that closed it shows it again
// only when it says something else.
export const SiteNotice: FC<SiteNoticeProps> = ({ notice }) => {
  const { t } = useTranslation();
  const bar = useRef<HTMLElement>(null);
  const [closedId, setClosedId] = useState<string | null>(null);

  useEffect(() => {
    setClosedId(getLocalStorage(LOCAL_STORAGE_KEYS.closedNotice));
  }, []);

  const isShown = Boolean(notice) && notice.id !== closedId;

  // What fills the window, such as the chat of a channel, leaves room for it.
  useEffect(() => {
    const element = bar.current;
    if (!isShown || !element) return undefined;
    const { style } = document.documentElement;
    const observer = new ResizeObserver(() =>
      style.setProperty('--site-notice', `${element.offsetHeight}px`),
    );
    observer.observe(element);
    return () => {
      observer.disconnect();
      style.removeProperty('--site-notice');
    };
  }, [isShown]);

  if (!isShown) return null;

  const close = () => {
    setClosedId(notice.id);
    setLocalStorage(LOCAL_STORAGE_KEYS.closedNotice, notice.id);
  };
  const isElsewhere = notice.linkUrl?.startsWith('https://');

  return (
    <aside ref={bar} className={styles.notice}>
      <p className={styles.text}>
        {/* The operator writes it in one language, whatever the page is in. */}
        <span dir="auto">{notice.text}</span>
        {notice.linkUrl && (
          <a
            href={notice.linkUrl}
            {...(isElsewhere && { target: '_blank', rel: 'noopener noreferrer' })}
          >
            {t(Localization.Platform.Shell.learnMore)}
          </a>
        )}
      </p>
      <button
        type="button"
        className={styles.close}
        aria-label={t(Localization.Platform.Account.close)}
        onClick={close}
      >
        <Icon icon={Cancel01Icon} size={18} />
      </button>
    </aside>
  );
};
