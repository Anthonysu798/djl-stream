import { FC, ReactNode, useContext } from 'react';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { ServerStatusContext } from '../../../utils/server-status-context';
import { postConfigUpdateToAPI } from '../../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../utils/input-statuses';
import { isValidUrl } from '../../../utils/validators';
import { useDraftFields } from '../../../utils/useDraft';
import { useSubmitStatus } from '../../../utils/useSubmitStatus';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { Localization } from '../../../types/localization';
import { UpdateArgs } from '../../../types/config-section';
import { FormStatusIndicator } from '../FormStatusIndicator';
import { TextField, TextFieldProps } from '../TextField';
import { ToggleSwitch } from '../ToggleSwitch';
import { Panel } from '../ui/AdminPage';
import { FieldFooter } from '../ui/Field';
import { Reveal } from '../ui/Reveal';
import { MessagePreview } from './MessagePreview';

type ChannelValues = Record<string, string | boolean>;

export type ChannelSettingsProps = {
  // The key under notifications in the config, and the last part of its endpoint.
  channel: 'browser' | 'discord';
  title: string;
  description: ReactNode;
  enableLabel: string;
  // Text fields shown while the channel is on. All are required.
  fields: (TextFieldProps & { type?: string })[];
  disabled?: boolean;
};

// One notification channel: a switch, its fields and a preview of the message,
// saved together.
export const ChannelSettings: FC<ChannelSettingsProps> = ({
  channel,
  title,
  description,
  enableLabel,
  fields,
  disabled = false,
}) => {
  const { t } = useTranslation();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};
  const saved = serverConfig.notifications?.[channel] as unknown as ChannelValues;
  const [values, setValues] = useDraftFields<ChannelValues>(saved ?? {});
  const [status, setStatus] = useSubmitStatus();

  const isEnabled = !!values.enabled;
  const hasChanged = ['enabled', ...fields.map(field => field.fieldName)].some(
    key => values[key] !== saved?.[key],
  );
  useUnsavedChanges(hasChanged);
  const isComplete =
    !isEnabled ||
    fields.every(({ fieldName, type }) => {
      const value = values[fieldName];
      return !!value && (type !== 'url' || isValidUrl(value as string));
    });

  const handleChange = ({ fieldName, value }: UpdateArgs) =>
    setValues(current => ({ ...current, [fieldName]: value }));

  const save = async () => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: `/notifications/${channel}`,
      data: { value: values },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: channel, value: values, path: 'notifications' });
        setStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => setStatus(STATUS_ERROR, message),
    });
  };

  return (
    <Panel title={title} description={description}>
      <ToggleSwitch
        fieldName={`${channel}Enabled`}
        label={enableLabel}
        checked={isEnabled}
        disabled={disabled}
        onChange={value => handleChange({ fieldName: 'enabled', value })}
      />
      <Reveal open={isEnabled}>
        {fields.map(field => (
          <TextField
            key={field.fieldName}
            {...field}
            required
            disabled={disabled}
            value={values[field.fieldName] as string}
            onChange={handleChange}
          />
        ))}
        <MessagePreview
          name={serverConfig.instanceDetails.name}
          message={values.goLiveMessage as string}
        />
      </Reveal>
      <FieldFooter open={hasChanged || !!status}>
        <FormStatusIndicator status={status} />
        <Button type="text" size="small" onClick={() => setValues(saved ?? {})}>
          {t(Localization.Admin.Form.reset)}
        </Button>
        <Button
          type="primary"
          size="small"
          disabled={!isComplete || !hasChanged}
          loading={status?.type === STATUS_PROCESSING}
          onClick={save}
        >
          {t(Localization.Admin.Form.save)}
        </Button>
      </FieldFooter>
    </Panel>
  );
};
