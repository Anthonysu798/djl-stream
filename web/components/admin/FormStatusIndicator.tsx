import { FC } from 'react';
import cn from 'classnames';
import { useTranslation } from 'next-export-i18n';
import { StatusState, STATUS_SUCCESS } from '../../utils/input-statuses';
import styles from './FormStatusIndicator.module.scss';

export type FormStatusIndicatorProps = {
  status: StatusState;
};

export const FormStatusIndicator: FC<FormStatusIndicatorProps> = ({ status }) => {
  const { t } = useTranslation();
  const { type, icon, message } = status || {};
  const isSuccess = type === STATUS_SUCCESS;
  const isEmpty = !message && !icon && !isSuccess;

  // The live region stays mounted so a status is announced when it arrives.
  return (
    <span className={cn(styles.region, isEmpty && styles.empty)} role="status">
      {!isEmpty && (
        <span className={cn(styles.status, styles[type])} key={`${type}-${message}`}>
          <span className={styles.icon}>
            {isSuccess ? (
              <svg viewBox="0 0 16 16" width="16" height="16" fill="none" aria-hidden="true">
                <circle cx="8" cy="8" r="8" fill="currentColor" />
                <path className={styles.check} d="M4.75 8.25 7 10.5l4.25-4.75" />
              </svg>
            ) : (
              icon
            )}
          </span>
          {message && <span>{t(message)}</span>}
        </span>
      )}
    </span>
  );
};
