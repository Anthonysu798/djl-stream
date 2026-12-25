import { useState, useContext, useEffect } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import {
  TextFieldWithSubmit,
  TEXTFIELD_TYPE_TEXTAREA,
  TEXTFIELD_TYPE_URL,
} from '../../TextFieldWithSubmit';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import {
  postConfigUpdateToAPI,
  TEXTFIELD_PROPS_INSTANCE_URL,
  TEXTFIELD_PROPS_SERVER_NAME,
  TEXTFIELD_PROPS_SERVER_SUMMARY,
  API_YP_SWITCH,
  FIELD_PROPS_YP,
  FIELD_PROPS_NSFW,
  FIELD_PROPS_HIDE_VIEWER_COUNT,
  API_SERVER_OFFLINE_MESSAGE,
  FIELD_PROPS_DISABLE_SEARCH_INDEXING,
} from '../../../../utils/config-constants';
import { UpdateArgs } from '../../../../types/config-section';
import { ToggleSwitch } from '../../ToggleSwitch';
import { EditLogo } from '../../EditLogo';
import { EditFavicon } from '../../EditFavicon';
import { Panel } from '../../ui/AdminPage';
import { Field } from '../../ui/Field';
import { CodeSetting } from '../../ui/CodeSetting';
import { PrivateStream } from './PrivateStream';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../../utils/input-statuses';
import { useDraftFields } from '../../../../utils/useDraft';
import { useSubmitStatus } from '../../../../utils/useSubmitStatus';
import { Localization } from '../../../../types/localization';

// eslint-disable-next-line react/function-component-definition
export default function EditInstanceDetails() {
  const { t } = useTranslation();
  const serverStatusData = useContext(ServerStatusContext);
  const { serverConfig, setFieldInConfigState } = serverStatusData || {};

  const { instanceDetails, yp, hideViewerCount, disableSearchIndexing } = serverConfig;
  const { instanceUrl } = yp;

  const [showDirectory, setShowDirectory] = useState(false);
  const [directoryStatus, setDirectoryStatus] = useSubmitStatus();

  const [formDataValues, setFormDataValues] = useDraftFields({
    ...instanceDetails,
    ...yp,
    hideViewerCount,
    disableSearchIndexing,
  });

  // The directory is not offered to new servers. One that is already listed can
  // still leave it, and the switch stays in place after it is turned off.
  useEffect(() => {
    if (yp.enabled) setShowDirectory(true);
  }, [yp.enabled]);

  const saveDirectoryEnabled = async (value: boolean) => {
    setDirectoryStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: API_YP_SWITCH,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({ fieldName: 'enabled', value, path: 'yp' });
        setDirectoryStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => setDirectoryStatus(STATUS_ERROR, message),
    });
  };

  // if instanceUrl is empty, we should also turn OFF the `enabled` field of directory.
  const handleSubmitInstanceUrl = () => {
    if (formDataValues.instanceUrl === '') {
      if (yp.enabled === true) {
        postConfigUpdateToAPI({
          apiPath: API_YP_SWITCH,
          data: { value: false },
        });
      }
    }
  };

  const handleFieldChange = ({ fieldName, value }: UpdateArgs) => {
    setFormDataValues({
      ...formDataValues,
      [fieldName]: value,
    });
  };

  function handleHideViewerCountChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'hideViewerCount', value: enabled });
  }

  function handleDisableSearchEngineIndexingChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'disableSearchIndexing', value: enabled });
  }

  const hasInstanceUrl = instanceUrl !== '';

  return (
    <>
      <Panel title={t(Localization.Admin.EditInstanceDetails.identityTitle)}>
        <TextFieldWithSubmit
          fieldName="name"
          {...TEXTFIELD_PROPS_SERVER_NAME}
          value={formDataValues.name}
          initialValue={instanceDetails.name}
          onChange={handleFieldChange}
        />
        <TextFieldWithSubmit
          fieldName="instanceUrl"
          {...TEXTFIELD_PROPS_INSTANCE_URL}
          value={formDataValues.instanceUrl}
          initialValue={yp.instanceUrl}
          type={TEXTFIELD_TYPE_URL}
          onChange={handleFieldChange}
          onSubmit={handleSubmitInstanceUrl}
        />
        <TextFieldWithSubmit
          fieldName="summary"
          {...TEXTFIELD_PROPS_SERVER_SUMMARY}
          type={TEXTFIELD_TYPE_TEXTAREA}
          value={formDataValues.summary}
          initialValue={instanceDetails.summary}
          onChange={handleFieldChange}
        />
        <Field
          label={t(Localization.Admin.EditInstanceDetails.offlineMessageLabel)}
          tip={t(Localization.Admin.EditInstanceDetails.offlineMessageDescription)}
          stacked
        >
          <CodeSetting
            label={t(Localization.Admin.EditInstanceDetails.offlineMessageLabel)}
            language="markdown"
            height="8rem"
            apiPath={API_SERVER_OFFLINE_MESSAGE}
            fieldName="offlineMessage"
            initialValue={instanceDetails.offlineMessage}
          />
        </Field>
      </Panel>

      <Panel title={t(Localization.Admin.EditInstanceDetails.imagesTitle)}>
        <EditLogo />
        <EditFavicon />
      </Panel>

      <PrivateStream />

      <Panel title={t(Localization.Admin.EditInstanceDetails.visibilityTitle)}>
        <ToggleSwitch
          fieldName="hideViewerCount"
          useSubmit
          {...FIELD_PROPS_HIDE_VIEWER_COUNT}
          checked={formDataValues.hideViewerCount}
          onChange={handleHideViewerCountChange}
        />
        <ToggleSwitch
          fieldName="disableSearchIndexing"
          useSubmit
          {...FIELD_PROPS_DISABLE_SEARCH_INDEXING}
          checked={formDataValues.disableSearchIndexing}
          onChange={handleDisableSearchEngineIndexingChange}
        />
        <ToggleSwitch
          fieldName="nsfw"
          useSubmit
          {...FIELD_PROPS_NSFW}
          checked={formDataValues.nsfw}
          disabled={!hasInstanceUrl}
        />
      </Panel>

      {showDirectory && (
        <Panel
          title={t(Localization.Admin.EditInstanceDetails.directoryTitle)}
          description={t(Localization.Admin.EditInstanceDetails.directoryDescription)}
        >
          <ToggleSwitch
            fieldName="enabled"
            {...FIELD_PROPS_YP}
            checked={yp.enabled}
            disabled={!hasInstanceUrl}
            status={directoryStatus}
            onChange={saveDirectoryEnabled}
          />
        </Panel>
      )}
    </>
  );
}
