import { FC, ReactNode } from 'react';
import { Button } from 'antd';
import { AnimatePresence, motion, useReducedMotion } from 'motion/react';
import { useTranslation } from '../../../utils/i18n';
import { Cancel01Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { RollingNumber } from '../../ui/RollingNumber/RollingNumber';
import styles from './SelectionBar.module.scss';

export type SelectionBarProps = {
  count: number;
  onClear: () => void;
  // What can be done to everything selected.
  children: ReactNode;
};

// Floats over the bottom of a table while rows are selected.
export const SelectionBar: FC<SelectionBarProps> = ({ count, onClear, children }) => {
  const { t } = useTranslation();
  const reduced = useReducedMotion();
  const { Data } = Localization.Admin;

  return (
    <div className={styles.dock}>
      <AnimatePresence>
        {count > 0 && (
          <motion.div
            className={styles.bar}
            role="toolbar"
            aria-label={t(Data.selectionActions)}
            initial={reduced ? { opacity: 0 } : { opacity: 0, y: 16, scale: 0.98 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={
              reduced
                ? { opacity: 0, transition: { duration: 0.1 } }
                : { opacity: 0, y: 10, transition: { duration: 0.14 } }
            }
            transition={{ type: 'spring', stiffness: 520, damping: 40 }}
          >
            <span className={styles.count} role="status">
              <RollingNumber value={count} /> {t(Data.selected)}
            </span>
            {children}
            <Button
              type="text"
              className={styles.clear}
              aria-label={t(Data.clearSelection)}
              icon={<Icon icon={Cancel01Icon} size={16} />}
              onClick={onClear}
            />
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
};
