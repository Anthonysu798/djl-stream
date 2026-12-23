import { Popconfirm, Select } from 'antd';
import { FC, useContext, useState } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { AlertMessageContext } from '../../utils/alert-message-context';
import { API_VIDEO_CODEC, postConfigUpdateToAPI } from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';
import { Translation } from '../ui/Translation/Translation';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Field, FieldFooter } from './ui/Field';
import styles from './CodecSelector.module.scss';

const { Video: Text } = Localization.Admin;

const CODECS: Record<string, { name: string; description: string }> = {
  libx264: { name: 'libx264', description: Text.codecX264 },
  h264_nvenc: { name: 'NVIDIA NVENC', description: Text.codecNvenc },
  h264_vaapi: { name: 'VA-API', description: Text.codecVaapi },
  h264_qsv: { name: 'Intel Quick Sync', description: Text.codecQsv },
  h264_v4l2m2m: { name: 'Video4Linux', description: Text.codecV4l2 },
  h264_omx: { name: 'OpenMAX', description: Text.codecOmx },
  h264_videotoolbox: { name: 'Apple VideoToolbox', description: Text.codecVideotoolbox },
};

export type CodecSelectorProps = {};

export const CodecSelector: FC<CodecSelectorProps> = () => {
  const { t } = useTranslation();
  const { online, serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const { videoCodec, supportedCodecs } = serverConfig || {};
  const { setMessage } = useContext(AlertMessageContext);
  const [status, setStatus] = useSubmitStatus();
  // Chosen but not confirmed yet.
  const [pending, setPending] = useState<string | null>(null);

  const save = async () => {
    const value = pending;
    setPending(null);
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_VIDEO_CODEC,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'videoCodec', value, path: '' });
        setStatus(STATUS_SUCCESS, t(Localization.Admin.StatusMessages.videoCodecUpdated));
        if (online) setMessage(t(Text.nextStream));
      },
      onError: (message: string) => setStatus(STATUS_ERROR, message),
    });
  };

  const current = CODECS[pending ?? videoCodec];

  return (
    <Field
      label={t(Text.codecLabel)}
      htmlFor="video-codec"
      tip={
        <Translation
          translationKey={Text.codecTip}
          defaultText="The wrong choice can make your stream unplayable."
        />
      }
      footer={
        <FieldFooter open={!!status}>
          <FormStatusIndicator status={status} />
        </FieldFooter>
      }
    >
      <Popconfirm
        title={t(Text.codecConfirm, { codec: CODECS[pending]?.name ?? pending })}
        open={pending !== null}
        onConfirm={save}
        onCancel={() => setPending(null)}
        okText={t(Text.codecChange)}
        cancelText={t(Localization.Common.cancel)}
      >
        <Select
          id="video-codec"
          className={styles.select}
          value={pending ?? videoCodec}
          onChange={value => value !== videoCodec && setPending(value)}
          options={supportedCodecs?.map(codec => ({
            value: codec,
            label: CODECS[codec]?.name ?? codec,
          }))}
        />
      </Popconfirm>
      {current && <p className={styles.note}>{t(current.description)}</p>}
    </Field>
  );
};
