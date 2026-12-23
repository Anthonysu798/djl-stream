import { Button } from 'antd';
import { FC } from 'react';
import { AlertCircleIcon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Icon } from '../Icon/Icon';
import Translation from '../Translation/Translation';
import { Localization } from '../../../types/localization';
import styles from './ComponentError.module.scss';

export type ComponentErrorProps = {
  message?: string;
  componentName: string;
  details?: string;
  retryFunction?: () => void;
};

const openBugReport = () => {
  window.open('https://github.com/Anthonysu798/djl-stream', '_blank');
};

export const ComponentError: FC<ComponentErrorProps> = ({
  message,
  componentName,
  details,
  retryFunction,
}: ComponentErrorProps) => {
  const { t } = useTranslation();

  return (
    <div className={styles.root} role="alert">
      <Icon icon={AlertCircleIcon} size={20} className={styles.icon} />
      <div className={styles.body}>
        <strong className={styles.title}>{t(Localization.Frontend.Error.title)}</strong>
        <p>{t(Localization.Frontend.Error.body)}</p>
        <code className={styles.details}>
          {message && (
            <span>
              <Translation
                translationKey={Localization.Frontend.componentError}
                defaultText="Error: {{message}}"
                vars={{ message }}
              />
            </span>
          )}
          <span>{t(Localization.Frontend.Error.component, { name: componentName })}</span>
          {details && <span>{details}</span>}
        </code>
        <div className={styles.actions}>
          {retryFunction && (
            <Button size="small" type="primary" onClick={retryFunction}>
              {t(Localization.Frontend.Error.retry)}
            </Button>
          )}
          <Button size="small" onClick={openBugReport}>
            {t(Localization.Frontend.Error.report)}
          </Button>
        </div>
      </div>
    </div>
  );
};
