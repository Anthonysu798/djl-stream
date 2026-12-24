import { FC, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { ServerStatusContext } from '../../utils/server-status-context';
import { API_VIDEO_RECONNECT_WAIT, postConfigUpdateToAPI } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { Localization } from '../../types/localization';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Panel } from './ui/AdminPage';
import { FieldFooter } from './ui/Field';
import { SliderField } from './ui/SliderField';

const { Video: Text } = Localization.Admin;

const MAX_SECONDS = 60;

// How long a stream waits when the connection to the broadcasting software
// drops. Also applies to a stream that is live now.
export const ReconnectWait: FC = () => {
  const { t } = useTranslation();
  const [status, setStatus] = useSubmitStatus();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext);
  const { reconnectWait } = serverConfig.videoSettings;
  const [seconds, setSeconds] = useState(reconnectWait);

  useEffect(() => {
    setSeconds(reconnectWait);
  }, [reconnectWait]);

  const save = async (value: number) => {
    if (value === reconnectWait) return;
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_VIDEO_RECONNECT_WAIT,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'reconnectWait', value, path: 'videoSettings' });
        setStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => {
        setSeconds(reconnectWait);
        setStatus(STATUS_ERROR, message);
      },
    });
  };

  return (
    <Panel title={t(Text.reconnectTitle)} description={t(Text.reconnectDescription)}>
      <SliderField
        label={t(Text.reconnectLabel)}
        value={seconds}
        min={0}
        max={MAX_SECONDS}
        step={5}
        reading={
          seconds > 0 ? t(Text.reconnectSeconds, { count: seconds }) : t(Text.reconnectNever)
        }
        note={t(seconds > 0 ? Text.reconnectNote : Text.reconnectNeverNote)}
        startLabel={t(Text.reconnectNever)}
        endLabel={t(Text.reconnectSeconds, { count: MAX_SECONDS })}
        onChange={setSeconds}
        onChangeComplete={save}
        footer={
          <FieldFooter open={!!status}>
            <FormStatusIndicator status={status} />
          </FieldFooter>
        }
      />
    </Panel>
  );
};
