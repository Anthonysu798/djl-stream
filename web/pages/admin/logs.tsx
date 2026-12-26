import { Alert } from 'antd';
import { useState, useEffect, ReactElement } from 'react';
import { useTranslation } from '../../utils/i18n';
import { LogTable } from '../../components/admin/LogTable';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { LOGS_ALL, fetchData } from '../../utils/apis';
import { Loader } from '../../components/ui/Loader/Loader';
import { Localization } from '../../types/localization';
import { AdminLayout } from '../../components/layouts/AdminLayout';

const FETCH_INTERVAL = 5 * 1000; // 5 sec

export default function Logs() {
  const { t } = useTranslation();
  const [logs, setLogs] = useState(null);
  const [failure, setFailure] = useState('');

  useEffect(() => {
    const getInfo = async () => {
      try {
        setLogs(await fetchData(LOGS_ALL));
        setFailure('');
      } catch (error) {
        console.log('==== error', error);
        setFailure(error.message);
      }
    };
    getInfo();
    const interval = setInterval(getInfo, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  return (
    <>
      <PageHeader
        title={t(Localization.Admin.LogTable.title)}
        description={t(Localization.Admin.LogTable.description)}
      />
      {failure && (
        <Alert
          type="error"
          showIcon
          title={t(Localization.Admin.LogTable.loadFailed)}
          description={failure}
        />
      )}
      {!logs && !failure && <Loader />}
      {logs && (
        <Panel flush>
          <LogTable logs={logs} initialPageSize={50} />
        </Panel>
      )}
    </>
  );
}

Logs.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
