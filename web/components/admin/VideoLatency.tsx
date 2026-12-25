import { useContext, useState, useEffect, FC } from 'react';
import { useTranslation } from '../../utils/i18n';
import { ServerStatusContext } from '../../utils/server-status-context';
import { AlertMessageContext } from '../../utils/alert-message-context';
import { API_VIDEO_SEGMENTS, postConfigUpdateToAPI } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { Localization } from '../../types/localization';
import { Translation } from '../ui/Translation/Translation';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Panel } from './ui/AdminPage';
import { FieldFooter } from './ui/Field';
import { SliderField } from './ui/SliderField';

const { Video: Text } = Localization.Admin;

const LEVELS = [
  { title: Text.latency0Title, note: Text.latency0 },
  { title: Text.latency1Title, note: Text.latency1 },
  { title: Text.latency2Title, note: Text.latency2 },
  { title: Text.latency3Title, note: Text.latency3 },
  { title: Text.latency4Title, note: Text.latency4 },
];

// eslint-disable-next-line import/prefer-default-export
export const VideoLatency: FC = () => {
  const { t } = useTranslation();
  const [status, setStatus] = useSubmitStatus();
  const { online, serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const { setMessage } = useContext(AlertMessageContext);
  const { latencyLevel } = serverConfig.videoSettings;
  const [level, setLevel] = useState(latencyLevel);

  useEffect(() => {
    setLevel(latencyLevel);
  }, [latencyLevel]);

  const save = async (value: number) => {
    if (value === latencyLevel) return;
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_VIDEO_SEGMENTS,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'latencyLevel', value, path: 'videoSettings' });
        setStatus(STATUS_SUCCESS);
        if (online) setMessage(t(Text.nextStream));
      },
      onError: (message: string) => {
        setLevel(latencyLevel);
        setStatus(STATUS_ERROR, message);
      },
    });
  };

  return (
    <Panel
      title={t(Text.latencyTitle)}
      description={
        <Translation
          translationKey={Text.latencyDescription}
          defaultText="How far viewers are behind you."
        />
      }
    >
      <SliderField
        label={t(Text.latencyLabel)}
        value={level}
        min={0}
        max={LEVELS.length - 1}
        stops={LEVELS.map((_, index) => index)}
        reading={LEVELS[level] && t(LEVELS[level].title)}
        note={LEVELS[level] && t(LEVELS[level].note)}
        startLabel={t(Text.latencyLow)}
        endLabel={t(Text.latencyHigh)}
        onChange={setLevel}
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
