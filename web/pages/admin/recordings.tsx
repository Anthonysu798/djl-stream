import { ReactElement, useCallback, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { fetchData, FETCH_INTERVAL, LIVE_FETCH_INTERVAL, RECORDINGS } from '../../utils/apis';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';
import { RecordingsResponse } from '../../interfaces/recording';
import { LoadFailed } from '../../components/admin/data/LoadFailed';
import { RecordingList } from '../../components/admin/recordings/RecordingList';
import { RecordingSettings } from '../../components/admin/recordings/RecordingSettings';
import { RecordingSpace } from '../../components/admin/recordings/RecordingSpace';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { AdminLayout } from '../../components/layouts/AdminLayout';

const { Recordings: R } = Localization.Admin;

const Recordings = () => {
  const { t } = useTranslation();
  const { broadcaster, serverConfig } = useContext(ServerStatusContext);
  const [response, setResponse] = useState<RecordingsResponse>();
  const [failed, setFailed] = useState(false);

  const load = useCallback(async () => {
    try {
      setResponse(await fetchData<RecordingsResponse>(RECORDINGS));
      setFailed(false);
    } catch (error) {
      console.error(error);
      setFailed(true);
    }
  }, []);

  const recordings = response?.recordings ?? [];
  const isChanging =
    !!broadcaster || recordings.some(({ state }) => state === 'recording' || state === 'repairing');

  // Also right after a stream has started or ended, or recording was turned on.
  useEffect(() => {
    load();
    const interval = setInterval(load, isChanging ? LIVE_FETCH_INTERVAL : FETCH_INTERVAL);
    return () => clearInterval(interval);
  }, [load, isChanging, serverConfig.recordings.enabled]);

  const used = recordings.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0);

  return (
    <>
      <PageHeader title={t(R.title)} description={t(R.description)} />
      <RecordingSettings usedBytes={used} />
      <RecordingSpace recordings={recordings} disk={response?.disk} />
      {failed && !response ? (
        <Panel>
          <LoadFailed onRetry={load} />
        </Panel>
      ) : (
        <RecordingList recordings={recordings} loading={!response} onChange={load} />
      )}
    </>
  );
};

Recordings.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default Recordings;
