import { FC } from 'react';
import { Localization } from '../../../types/localization';
import { useTranslation } from '../../../utils/useTranslation';
import { PageHeader, Panel } from '../../admin/ui/AdminPage';
import { LoadFailed } from '../discover/Notice/Notice';
import { ConnectionFields } from './ConnectionFields';
import { SetupAdvice } from './SetupAdvice';
import { useCreatorStatus } from './useCreatorStatus';
import styles from './SetupPage.module.scss';

const { Creator } = Localization.Platform;

// Everything that the broadcasting software asks for.
export const SetupPage: FC = () => {
  const { t } = useTranslation();
  const { status, error, refresh } = useCreatorStatus();
  if (error && !status) return <LoadFailed error={error} retry={refresh} />;
  return (
    <>
      <PageHeader title={t(Creator.setup)} description={t(Creator.connectHint)} />
      <div className={styles.columns}>
        <Panel title={t(Creator.connectTitle)}>
          <ConnectionFields serverUrl={status?.serverUrl} canReset />
        </Panel>
        <Panel title={t(Creator.adviceTitle)}>
          <SetupAdvice />
        </Panel>
      </div>
    </>
  );
};
