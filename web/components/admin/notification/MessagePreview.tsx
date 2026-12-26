import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Localization } from '../../../types/localization';
import { NEXT_PUBLIC_API_HOST } from '../../../utils/apis';
import styles from './MessagePreview.module.scss';

export type MessagePreviewProps = {
  name: string;
  message: string;
};

// What people receive, updated while you type.
export const MessagePreview: FC<MessagePreviewProps> = ({ name, message }) => {
  const { t } = useTranslation();
  return (
    <figure className={styles.preview}>
      <figcaption>{t(Localization.Admin.Notifications.preview)}</figcaption>
      <div className={styles.card}>
        <img src={`${NEXT_PUBLIC_API_HOST}logo`} alt="" />
        <div className={styles.text}>
          <div className={styles.heading}>
            <strong>{name}</strong>
            <span>{t(Localization.Admin.Notifications.now)}</span>
          </div>
          <p>{message}</p>
        </div>
      </div>
    </figure>
  );
};
