import { FC, useEffect, useState } from 'react';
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
  const [closedId, setClosedId] = useState<string | null>(null);

  useEffect(() => {
    setClosedId(getLocalStorage(LOCAL_STORAGE_KEYS.closedNotice));
  }, []);

  if (!notice || notice.id === closedId) return null;

  const close = () => {
    setClosedId(notice.id);
    setLocalStorage(LOCAL_STORAGE_KEYS.closedNotice, notice.id);
  };
  const isElsewhere = notice.linkUrl?.startsWith('https://');

  return (
    <aside className={styles.notice}>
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
