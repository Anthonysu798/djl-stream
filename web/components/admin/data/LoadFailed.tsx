import { FC } from 'react';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { Alert02Icon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { EmptyState } from '../ui/AdminPage';

// Stands in for a list that could not be read, so that a failure is never
// mistaken for an empty list.
export const LoadFailed: FC<{ onRetry: () => void }> = ({ onRetry }) => {
  const { t } = useTranslation();
  const { Data } = Localization.Admin;
  return (
    <div role="alert">
      <EmptyState
        icon={<Icon icon={Alert02Icon} size={20} />}
        title={t(Data.loadFailed)}
        action={<Button onClick={onRetry}>{t(Data.retry)}</Button>}
      >
        {t(Data.loadFailedHint)}
      </EmptyState>
    </div>
  );
};
