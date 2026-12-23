import { Button } from 'antd';
import { FC } from 'react';
import { useTranslation } from 'next-export-i18n';
import { Notification03Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import styles from './ActionButton/ActionButton.module.scss';

export type NotifyButtonProps = {
  text?: string;
  onClick?: () => void;
  id?: string;
  // The page's one main action, for when following is not on offer.
  primary?: boolean;
};

export const NotifyButton: FC<NotifyButtonProps> = ({
  onClick,
  text,
  primary = false,
  id = 'notify-button',
}) => {
  const { t } = useTranslation();

  return (
    <Button
      type={primary ? 'primary' : 'default'}
      className={styles.button}
      icon={<Icon icon={Notification03Icon} size={18} className={styles.ring} />}
      onClick={onClick}
      id={id}
    >
      {text || t(Localization.Frontend.notify)}
    </Button>
  );
};
