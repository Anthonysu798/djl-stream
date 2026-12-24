import { useContext } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { fetchData, STREAM_ALLOW, STREAM_END } from '../../../utils/apis';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Localization } from '../../../types/localization';
import { useToastStack } from '../../arc/toast-stack/toast-stack';
import { confirmAction } from '../data/confirmAction';

const { EndStream: E } = Localization.Admin;

export type StreamEnd = {
  // Asks first, then takes the stream offline.
  endStream: () => void;
  // Lets a stream that was ended here come back.
  allowStream: () => Promise<void>;
};

export const useStreamEnd = (): StreamEnd => {
  const { t } = useTranslation();
  const { toast } = useToastStack();
  const { refreshStatus } = useContext(ServerStatusContext);

  const run = async (url: string, done: string, hint: string, failed: string) => {
    try {
      await fetchData(url, { method: 'POST' });
      toast({ type: 'success', title: t(done), description: t(hint) });
      return true;
    } catch (error) {
      toast({ type: 'error', title: t(failed), description: error?.message });
      return false;
    } finally {
      await refreshStatus();
    }
  };

  return {
    endStream: () => {
      confirmAction({
        title: t(E.title),
        content: `${t(E.viewers)} ${t(E.software)} ${t(E.again)}`,
        okText: t(E.action),
        cancelText: t(E.cancel),
        danger: true,
        onOk: () => run(STREAM_END, E.done, E.doneHint, E.failed),
      });
    },
    allowStream: async () => {
      await run(STREAM_ALLOW, E.allowDone, E.allowDoneHint, E.allowFailed);
    },
  };
};
