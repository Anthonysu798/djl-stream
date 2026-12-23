import { Button } from 'antd';
import { FC, useContext, useEffect, useRef, useState } from 'react';
import { useTranslation } from '../../utils/useTranslation';
import { UpdateArgs } from '../../types/config-section';
import { postConfigUpdateToAPI, RESET_TIMEOUT } from '../../utils/config-constants';
import {
  createInputStatus,
  StatusState,
  STATUS_ERROR,
  STATUS_PROCESSING,
  STATUS_SUCCESS,
} from '../../utils/input-statuses';
import { ServerStatusContext } from '../../utils/server-status-context';
import { useUnsavedChanges } from '../../utils/unsavedChanges';
import { FormStatusIndicator } from './FormStatusIndicator';
import { TextField, TextFieldProps } from './TextField';
import { FieldFooter } from './ui/Field';
import { Localization } from '../../types/localization';

export const TEXTFIELD_TYPE_TEXTAREA = 'textarea';
export const TEXTFIELD_TYPE_URL = 'url';

export type TextFieldWithSubmitProps = TextFieldProps & {
  apiPath: string;
  configPath?: string;
  initialValue?: string;
  hasComplexityRequirements?: boolean;
  // Returns what is wrong with a value the server would accept but not work with.
  validate?: (value: string) => string | undefined;
};

export const TextFieldWithSubmit: FC<TextFieldWithSubmitProps> = ({
  apiPath,
  configPath = '',
  initialValue = '',
  useTrim,
  useTrimLead,
  validate,
  ...textFieldProps // rest of props
}) => {
  const { t } = useTranslation();
  const [submitStatus, setSubmitStatus] = useState<StatusState>(null);

  // The value last accepted by the server, for callers whose initialValue does
  // not follow a save.
  const [savedValue, setSavedValue] = useState<string | number>();

  const serverStatusData = useContext(ServerStatusContext);
  const { setFieldInConfigState } = serverStatusData || {};

  const resetTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(resetTimer.current), []);

  const { fieldName, required, status, type, value, onChange, onPressEnter, onSubmit } =
    textFieldProps;

  const isMissing = required && (value === '' || value === null);
  const hasChanged = !isMissing && value !== initialValue && value !== savedValue;

  useUnsavedChanges(hasChanged);

  // A status belongs to the value it was given for.
  useEffect(() => {
    clearTimeout(resetTimer.current);
    setSubmitStatus(null);
  }, [value]);

  // if field is required but value is empty, or equals initial value, then don't show submit/update button. otherwise clear out any result messaging and display button.
  const handleChange = ({ fieldName: changedFieldName, value: changedValue }: UpdateArgs) => {
    if (onChange) {
      let newValue: string = changedValue;
      if (useTrim) {
        newValue = changedValue.trim();
      } else if (useTrimLead) {
        newValue = changedValue.replace(/^\s+/g, '');
      }
      onChange({
        fieldName: changedFieldName,
        value: newValue,
      });
    }
  };

  // if you blur a required field with an empty value, restore its original value in state (parent's state), if an onChange from parent is available.
  const handleBlur = ({ value: changedValue }: UpdateArgs) => {
    if (onChange && required && changedValue === '') {
      onChange({ fieldName, value: initialValue });
    }
  };

  // how to get current value of input
  const handleSubmit = async () => {
    const problem = validate?.(`${value}`);
    if (problem) {
      setSubmitStatus(createInputStatus(STATUS_ERROR, problem));
      return;
    }
    if ((required && value !== '') || value !== initialValue) {
      setSubmitStatus(createInputStatus(STATUS_PROCESSING));

      await postConfigUpdateToAPI({
        apiPath,
        data: { value },
        onSuccess: () => {
          setFieldInConfigState({ fieldName, value, path: configPath });
          setSavedValue(value);
          setSubmitStatus(createInputStatus(STATUS_SUCCESS));
          clearTimeout(resetTimer.current);
          resetTimer.current = setTimeout(() => setSubmitStatus(null), RESET_TIMEOUT);
          onSubmit?.();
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
    }
  };

  const handlePressEnter = () => {
    onPressEnter?.();
    if (hasChanged && type !== TEXTFIELD_TYPE_TEXTAREA) {
      handleSubmit();
    }
  };

  const currentStatus = status || submitStatus;

  return (
    <TextField
      {...textFieldProps}
      status={currentStatus}
      onSubmit={null}
      onBlur={handleBlur}
      onChange={handleChange}
      onPressEnter={handlePressEnter}
      onHandleSubmit={handleSubmit}
      footer={
        <FieldFooter open={hasChanged || !!currentStatus}>
          <FormStatusIndicator status={currentStatus} />
          {hasChanged && (
            <>
              <Button
                size="small"
                type="text"
                onClick={() => onChange?.({ fieldName, value: initialValue })}
              >
                {t(Localization.Admin.Form.reset)}
              </Button>
              <Button
                type="primary"
                size="small"
                onClick={handleSubmit}
                loading={submitStatus?.type === STATUS_PROCESSING}
              >
                {t(Localization.Admin.Form.save)}
              </Button>
            </>
          )}
        </FieldFooter>
      }
    />
  );
};
