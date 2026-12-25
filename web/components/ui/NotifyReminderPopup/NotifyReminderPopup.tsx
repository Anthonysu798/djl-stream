import React, { useState, useEffect, FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../Icon/Icon';
import styles from './NotifyReminderPopup.module.scss';
import { Popover } from '../Popover/Popover';

export type NotifyReminderPopupProps = {
  open: boolean;
  children: React.ReactNode;
  notificationClicked: () => void;
  notificationClosed: () => void;
};

export const NotifyReminderPopup: FC<NotifyReminderPopupProps> = ({
  children,
  open,
  notificationClicked,
  notificationClosed,
}) => {
  const [openPopup, setOpenPopup] = useState(open);
  const [mounted, setMounted] = useState(false);
  const { t } = useTranslation();

  useEffect(() => {
    setOpenPopup(open);
  }, [open]);

  useEffect(() => {
    setMounted(true);
  }, []);

  const title = <div className={styles.title}>{t(Localization.Frontend.NotifyReminder.title)}</div>;

  const popupClicked = e => {
    e.stopPropagation();
    notificationClicked();
  };

  const popupKeyDown = e => {
    // The close button inside answers its own keys.
    if (e.target !== e.currentTarget || (e.key !== 'Enter' && e.key !== ' ')) return;
    e.preventDefault();
    popupClicked(e);
  };

  const popupClosed = e => {
    e.stopPropagation();
    setOpenPopup(false);
    notificationClosed();
  };

  const content = (
    <div onClick={popupClicked} onKeyDown={popupKeyDown} role="button" tabIndex={0}>
      <button
        type="button"
        aria-label={t(Localization.Frontend.Page.close)}
        className={styles.closebutton}
        onClick={popupClosed}
      >
        <Icon icon={Cancel01Icon} size={16} />
      </button>
      <div className={styles.contentbutton}>
        {t(Localization.Frontend.NotifyReminder.description)}
      </div>
    </div>
  );

  return (
    mounted && (
      <Popover open={openPopup} title={title} content={content}>
        {children}
      </Popover>
    )
  );
};
