import { FC, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../../utils/useTranslation';
import { API_RECORDINGS_ENABLED, API_RECORDINGS_LIMIT } from '../../../utils/config-constants';
import { readableBytes } from '../../../utils/format';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { Localization } from '../../../types/localization';
import { TEXTFIELD_TYPE_NUMBER } from '../TextField';
import { TextFieldWithSubmit } from '../TextFieldWithSubmit';
import { ToggleSwitch } from '../ToggleSwitch';
import { Panel } from '../ui/AdminPage';
import styles from './Recordings.module.scss';

const { Recordings: R } = Localization.Admin;

export type RecordingSettingsProps = {
  // What all recordings take together.
  usedBytes: number;
};

export const RecordingSettings: FC<RecordingSettingsProps> = ({ usedBytes }) => {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext);
  const { enabled, limitGigabytes } = serverConfig.recordings;
  const [limit, setLimit] = useState(limitGigabytes);

  useEffect(() => {
    setLimit(limitGigabytes);
  }, [limitGigabytes]);

  // Said before it is saved, because the next recording then deletes files.
  const isOverLimit = limit > 0 && usedBytes > limit * 1024 ** 3;

  return (
    <Panel>
      <ToggleSwitch
        fieldName="enabled"
        configPath="recordings"
        apiPath={API_RECORDINGS_ENABLED}
        useSubmit
        label={t(R.record)}
        tip={t(R.recordTip)}
        checked={enabled}
      />
      <TextFieldWithSubmit
        fieldName="limitGigabytes"
        configPath="recordings"
        apiPath={API_RECORDINGS_LIMIT}
        type={TEXTFIELD_TYPE_NUMBER}
        min={0}
        maxLength={6}
        unit="GB"
        label={t(R.limit)}
        tip={t(R.limitTip)}
        value={limit}
        initialValue={limitGigabytes as unknown as string}
        onChange={({ value }) => setLimit(value ?? 0)}
      />
      {isOverLimit && (
        <p className={styles.overLimit} role="status">
          {t(R.limitOver, { size: readableBytes(usedBytes) })}
        </p>
      )}
    </Panel>
  );
};
