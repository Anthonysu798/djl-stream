import { FC } from 'react';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { Button, Spin } from 'antd';
import {
  Alert02Icon,
  Cancel01Icon,
  CheckmarkCircle02Icon,
  Image01Icon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import styles from './UploadQueue.module.scss';

export type UploadItem = {
  id: string;
  name: string;
  status: 'uploading' | 'done' | 'error';
  // Why it failed.
  message?: string;
  // An image address to show before the upload has finished.
  preview?: string;
};

export type UploadQueueProps = {
  items: UploadItem[];
  onDismiss: (id: string) => void;
  fallbackIcon?: IconProps['icon'];
};

// What is happening to each file someone just dropped.
export const UploadQueue: FC<UploadQueueProps> = ({
  items,
  onDismiss,
  fallbackIcon = Image01Icon,
}) => {
  const { t } = useTranslation();
  const reduced = useReducedMotion();
  const { Upload } = Localization.Admin;
  const status = { uploading: Upload.uploading, done: Upload.done, error: Upload.failed };

  return (
    <ul className={styles.queue} aria-live="polite">
      <AnimatePresence initial={false}>
        {items.map(item => (
          <motion.li
            key={item.id}
            className={styles.clip}
            initial={reduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={reduced ? { opacity: 0 } : { opacity: 0, height: 0 }}
            transition={{ duration: 0.2, ease: [0.22, 1, 0.36, 1] }}
          >
            <div className={styles.item} data-status={item.status}>
              <span className={styles.preview}>
                {item.preview ? (
                  <img src={item.preview} alt="" />
                ) : (
                  <Icon icon={fallbackIcon} size={18} />
                )}
              </span>
              <span className={styles.text}>
                <span className={styles.name}>{item.name}</span>
                <span className={styles.status}>{item.message || t(status[item.status])}</span>
              </span>
              {item.status === 'uploading' && <Spin size="small" />}
              {item.status === 'done' && <Icon icon={CheckmarkCircle02Icon} size={18} />}
              {item.status === 'error' && (
                <>
                  <Icon icon={Alert02Icon} size={18} />
                  <Button
                    type="text"
                    size="small"
                    aria-label={t(Upload.dismiss, { name: item.name })}
                    icon={<Icon icon={Cancel01Icon} size={15} />}
                    onClick={() => onDismiss(item.id)}
                  />
                </>
              )}
            </div>
          </motion.li>
        ))}
      </AnimatePresence>
    </ul>
  );
};
