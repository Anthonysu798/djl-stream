import { Alert, Button } from 'antd';
import { useContext } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import { UpdateArgs } from '../../../../types/config-section';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { AlertMessageContext } from '../../../../utils/alert-message-context';

import {
  postConfigUpdateToAPI,
  API_S3_INFO,
  S3_TEXT_FIELDS_INFO,
} from '../../../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../../utils/input-statuses';
import { useDraftFields } from '../../../../utils/useDraft';
import { useSubmitStatus } from '../../../../utils/useSubmitStatus';
import { useUnsavedChanges } from '../../../../utils/unsavedChanges';
import { Localization } from '../../../../types/localization';
import { TextField } from '../../TextField';
import { FormStatusIndicator } from '../../FormStatusIndicator';
import { isValidUrl } from '../../../../utils/validators';
import { ToggleSwitch } from '../../ToggleSwitch';
import { Disclosure } from '../../ui/Disclosure';
import { FieldFooter } from '../../ui/Field';
import { Reveal } from '../../ui/Reveal';

// we could probably add more detailed checks here
// `currentValues` is what's currently in the global store and in the db
function checkSaveable(formValues: any, currentValues: any) {
  const { endpoint, accessKey, secret, bucket, region, enabled, acl, forcePathStyle, pathPrefix } =
    formValues;
  // if fields are filled out and different from what's in store, then return true
  if (enabled) {
    if (!!endpoint && isValidUrl(endpoint) && !!accessKey && !!secret && !!bucket && !!region) {
      if (
        enabled !== currentValues.enabled ||
        endpoint !== currentValues.endpoint ||
        accessKey !== currentValues.accessKey ||
        secret !== currentValues.secret ||
        bucket !== currentValues.bucket ||
        region !== currentValues.region ||
        pathPrefix !== currentValues.pathPrefix ||
        (!currentValues.acl && acl !== '') ||
        (!!currentValues.acl && acl !== currentValues.acl) ||
        forcePathStyle !== currentValues.forcePathStyle
      ) {
        return true;
      }
    }
  } else if (enabled !== currentValues.enabled) {
    return true;
  }
  return false;
}

// eslint-disable-next-line react/function-component-definition
export default function EditStorage() {
  const { t } = useTranslation();
  const [submitStatus, setSubmitStatus] = useSubmitStatus();
  const serverStatusData = useContext(ServerStatusContext);
  const { serverConfig, setFieldInConfigState } = serverStatusData || {};

  const { setMessage: setAlertMessage } = useContext(AlertMessageContext);

  const { s3 } = serverConfig;
  const {
    accessKey = '',
    acl = '',
    bucket = '',
    enabled = false,
    endpoint = '',
    region = '',
    secret = '',
    pathPrefix = '',
    forcePathStyle = false,
  } = s3;

  const saved = {
    accessKey,
    acl,
    bucket,
    enabled,
    endpoint,
    region,
    secret,
    pathPrefix,
    forcePathStyle,
  };
  const [formDataValues, setFormDataValues] = useDraftFields<Record<string, any>>(saved);
  useUnsavedChanges(JSON.stringify(formDataValues) !== JSON.stringify(saved));

  // update individual values in state
  const handleFieldChange = ({ fieldName, value }: UpdateArgs) => {
    setFormDataValues({
      ...formDataValues,
      [fieldName]: value,
    });
  };

  // posts the whole state
  const handleSave = async () => {
    setSubmitStatus(STATUS_PROCESSING);
    const postValue = formDataValues;
    if (postValue?.servingEndpoint) {
      postValue.servingEndpoint = postValue?.servingEndpoint?.replace(/\/+$/g, '');
    }

    await postConfigUpdateToAPI({
      apiPath: API_S3_INFO,
      data: { value: postValue },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 's3', value: postValue, path: '' });
        setSubmitStatus(STATUS_SUCCESS);
        setAlertMessage(t(Localization.Admin.Storage.nextStream));
      },
      onError: (message: string) => {
        setSubmitStatus(STATUS_ERROR, message);
      },
    });
  };

  // toggle switch.
  const handleSwitchChange = (storageEnabled: boolean) => {
    handleFieldChange({ fieldName: 'enabled', value: storageEnabled });
  };

  const handleForcePathStyleSwitchChange = (forcePathStyleEnabled: boolean) => {
    handleFieldChange({ fieldName: 'forcePathStyle', value: forcePathStyleEnabled });
  };

  const isSaveable = checkSaveable(formDataValues, s3);

  return (
    <>
      {serverConfig.privateStream?.enabled && formDataValues.enabled && (
        <Alert type="warning" showIcon title={t(Localization.Admin.PrivateStream.storageWarning)} />
      )}
      <ToggleSwitch
        fieldName="enabled"
        label={t(Localization.Admin.Storage.enable)}
        tip={t(Localization.Admin.Storage.enableTip)}
        checked={formDataValues.enabled}
        onChange={handleSwitchChange}
      />
      <Reveal open={formDataValues.enabled}>
        <TextField
          {...S3_TEXT_FIELDS_INFO.endpoint}
          value={formDataValues.endpoint}
          onChange={handleFieldChange}
        />
        <TextField
          {...S3_TEXT_FIELDS_INFO.accessKey}
          value={formDataValues.accessKey}
          onChange={handleFieldChange}
        />
        <TextField
          {...S3_TEXT_FIELDS_INFO.secret}
          value={formDataValues.secret}
          onChange={handleFieldChange}
        />
        <TextField
          {...S3_TEXT_FIELDS_INFO.bucket}
          value={formDataValues.bucket}
          onChange={handleFieldChange}
        />
        <TextField
          {...S3_TEXT_FIELDS_INFO.region}
          value={formDataValues.region}
          onChange={handleFieldChange}
        />
        <Disclosure title={t(Localization.Admin.Storage.optional)} plain>
          <TextField
            {...S3_TEXT_FIELDS_INFO.acl}
            value={formDataValues.acl}
            onChange={handleFieldChange}
          />
          <TextField
            {...S3_TEXT_FIELDS_INFO.pathPrefix}
            value={formDataValues.pathPrefix}
            onChange={handleFieldChange}
          />
          <ToggleSwitch
            {...S3_TEXT_FIELDS_INFO.forcePathStyle}
            fieldName="forcePathStyle"
            checked={formDataValues.forcePathStyle}
            onChange={handleForcePathStyleSwitchChange}
          />
        </Disclosure>
      </Reveal>
      <FieldFooter open={isSaveable || !!submitStatus}>
        <FormStatusIndicator status={submitStatus} />
        <Button
          type="primary"
          onClick={handleSave}
          disabled={!isSaveable}
          loading={submitStatus?.type === STATUS_PROCESSING}
        >
          {t(Localization.Admin.Form.save)}
        </Button>
      </FieldFooter>
    </>
  );
}
