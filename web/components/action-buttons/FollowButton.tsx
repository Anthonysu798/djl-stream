import { Button, ButtonProps } from 'antd';
import { FC } from 'react';
import { useTranslation } from 'next-export-i18n';
import { FavouriteIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../types/localization';
import { Icon } from '../ui/Icon/Icon';
import styles from './ActionButton/ActionButton.module.scss';

export type FollowButtonProps = ButtonProps & {
  onClick?: () => void;
  props?: ButtonProps;
};

export const FollowButton: FC<FollowButtonProps> = ({ onClick, props, id = 'follow-button' }) => {
  const { t } = useTranslation();
  return (
    <Button
      {...props}
      type="primary"
      className={styles.button}
      icon={<Icon icon={FavouriteIcon} size={18} className={styles.beat} />}
      onClick={onClick}
      id={id}
    >
      {t(Localization.Frontend.follow)}
    </Button>
  );
};
