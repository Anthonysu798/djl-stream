import { FC } from 'react';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { SearchRemoveIcon } from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { EmptyState } from '../ui/AdminPage';

// Rows exist, but the search or filter hides them all.
export const NoMatches: FC<{ onClear: () => void }> = ({ onClear }) => {
  const { t } = useTranslation();
  const { Data } = Localization.Admin;
  return (
    <EmptyState
      icon={<Icon icon={SearchRemoveIcon} size={20} />}
      title={t(Data.noMatches)}
      action={<Button onClick={onClear}>{t(Data.clearFilters)}</Button>}
    >
      {t(Data.noMatchesHint)}
    </EmptyState>
  );
};
