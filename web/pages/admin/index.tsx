import { useState, useEffect, useContext, ReactElement } from 'react';
import { useTranslation } from '../../utils/i18n';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Offline } from '../../components/admin/Offline';
import { LiveOverview } from '../../components/admin/overview/LiveOverview';
import { LOGS_WARN, fetchData, FETCH_INTERVAL } from '../../utils/apis';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Loader } from '../../components/ui/Loader/Loader';
import { Localization } from '../../types/localization';

export default function Home() {
  const { t } = useTranslation();
  const { broadcaster, serverConfig, versionNumber, error } = useContext(ServerStatusContext);
  const [logs, setLogs] = useState([]);

  useEffect(() => {
    const getLogs = async () => {
      try {
        setLogs(await fetchData(LOGS_WARN));
      } catch (e) {
        console.log('==== error', e);
      }
    };
    getLogs();
    const interval = setInterval(getLogs, FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, []);

  // Until the first status arrives the context holds its placeholder version.
  // Without this wait a live server would open on the offline page for a beat.
  if (!broadcaster && versionNumber === '0.0.0' && !error?.type) {
    return <Loader>{t(Localization.Admin.Home.loading)}</Loader>;
  }

  if (!broadcaster) {
    return <Offline logs={logs} config={serverConfig} />;
  }

  return <LiveOverview logs={logs} />;
}

Home.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
