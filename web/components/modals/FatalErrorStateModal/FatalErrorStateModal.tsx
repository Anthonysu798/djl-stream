import { Button } from 'antd';
import { FC, useState } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { Alert02Icon } from '@hugeicons/core-free-icons';
import { Icon } from '../../ui/Icon/Icon';
import { Modal } from '../../ui/Modal/Modal';
import { Localization } from '../../../types/localization';
import styles from './FatalErrorStateModal.module.scss';

export type FatalErrorStateModalProps = {
  title: string;
  message: string;
};

export const FatalErrorStateModal: FC<FatalErrorStateModalProps> = ({ title, message }) => {
  const { t } = useTranslation();
  const [isOpen, setOpen] = useState(true);

  return (
    <Modal
      title={
        <span className={styles.title}>
          <span className={styles.icon}>
            <Icon icon={Alert02Icon} size={20} />
          </span>
          {title}
        </span>
      }
      keyboard={false}
      open={isOpen}
      handleCancel={() => setOpen(false)}
      footer={
        <Button type="primary" onClick={() => window.location.reload()}>
          {t(Localization.Frontend.FatalError.reload)}
        </Button>
      }
    >
      <p className={styles.message}>{message}</p>
    </Modal>
  );
};
