// This is a wrapper for the Ant Switch component.
// This one is styled to match the form-textfield component.
// If `useSubmit` is true it posts to the config API itself, and calls onChange
// only once that has been accepted, so a failed save does not look saved.

import { useState, useContext, useEffect, useId, useRef, FC } from 'react';
import { Switch } from 'antd';
import { useTranslation } from '../../utils/useTranslation';
import {
  createInputStatus,
  StatusState,
  STATUS_ERROR,
  STATUS_PROCESSING,
  STATUS_SUCCESS,
} from '../../utils/input-statuses';
import { Localization } from '../../types/localization';
import { FormStatusIndicator } from './FormStatusIndicator';
import { Field } from './ui/Field';

import { RESET_TIMEOUT, postConfigUpdateToAPI } from '../../utils/config-constants';
import { ServerStatusContext } from '../../utils/server-status-context';

export type ToggleSwitchProps = {
  fieldName: string;

  apiPath?: string;
  checked?: boolean;
  reversed?: boolean;
  configPath?: string;
  disabled?: boolean;
  label?: string;
  tip?: string;
  useSubmit?: boolean;
  // For callers that save the change themselves.
  status?: StatusState;
  onChange?: (arg: boolean) => void;
};

export const ToggleSwitch: FC<ToggleSwitchProps> = ({
  apiPath = '',
  checked = false,
  reversed = false,
  configPath = '',
  disabled = false,
  fieldName,
  label = '',
  tip = '',
  useSubmit = false,
  status = null,
  onChange = null,
}) => {
  const { t } = useTranslation();
  const [submitStatus, setSubmitStatus] = useState<StatusState>(null);

  const labelId = useId();
  const resetTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(resetTimer.current), []);

  const serverStatusData = useContext(ServerStatusContext);
  const { setFieldInConfigState } = serverStatusData || {};

  const resetStates = () => {
    setSubmitStatus(null);
    clearTimeout(resetTimer.current);
  };

  const handleChange = async (isChecked: boolean) => {
    if (useSubmit) {
      setSubmitStatus(createInputStatus(STATUS_PROCESSING));
      const isCheckedSend = reversed ? !isChecked : isChecked;

      await postConfigUpdateToAPI({
        apiPath,
        data: { value: isCheckedSend },
        onSuccess: () => {
          setFieldInConfigState({ fieldName, value: isCheckedSend, path: configPath });
          setSubmitStatus(createInputStatus(STATUS_SUCCESS));
          onChange?.(isChecked);
        },
        onError: (message: string) => {
          setSubmitStatus(
            createInputStatus(
              STATUS_ERROR,
              t(Localization.Admin.StatusMessages.thereWasAnError, { message }),
            ),
          );
        },
      });
      clearTimeout(resetTimer.current);
      resetTimer.current = setTimeout(resetStates, RESET_TIMEOUT);
    } else {
      onChange?.(isChecked);
    }
  };

  const currentStatus = status || submitStatus;
  const loading = currentStatus?.type === STATUS_PROCESSING;
  return (
    <Field label={label} tip={tip} labelId={labelId} compact>
      {!loading && <FormStatusIndicator status={currentStatus} />}
      <Switch
        className={`switch field-${fieldName}`}
        loading={loading}
        onChange={handleChange}
        checked={checked}
        disabled={disabled}
        aria-labelledby={label ? labelId : undefined}
      />
    </Field>
  );
};
