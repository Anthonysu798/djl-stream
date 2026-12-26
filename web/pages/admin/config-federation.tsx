import { Modal, Button, Alert } from 'antd';
import { ReactElement, useContext, useState, FC } from 'react';
import { useTranslation } from '../../utils/i18n';
import {
  TEXTFIELD_TYPE_TEXT,
  TEXTFIELD_TYPE_TEXTAREA,
  TEXTFIELD_TYPE_URL,
} from '../../components/admin/TextField';
import { TextFieldWithSubmit } from '../../components/admin/TextFieldWithSubmit';
import { ToggleSwitch } from '../../components/admin/ToggleSwitch';
import { EditValueArray } from '../../components/admin/EditValueArray';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { Field } from '../../components/admin/ui/Field';
import { CopyButton } from '../../components/arc/copy-button/copy-button';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import { Translation } from '../../components/ui/Translation/Translation';
import { UpdateArgs } from '../../types/config-section';
import { Localization } from '../../types/localization';
import {
  FIELD_PROPS_ENABLE_FEDERATION,
  TEXTFIELD_PROPS_FEDERATION_LIVE_MESSAGE,
  TEXTFIELD_PROPS_FEDERATION_DEFAULT_USER,
  FIELD_PROPS_FEDERATION_IS_PRIVATE,
  FIELD_PROPS_SHOW_FEDERATION_ENGAGEMENT,
  FIELD_PROPS_FEDERATION_ENABLE_QUOTES,
  FIELD_PROPS_FEDERATION_HIDE_FOLLOWERS,
  TEXTFIELD_PROPS_FEDERATION_INSTANCE_URL,
  postConfigUpdateToAPI,
  API_FEDERATION_BLOCKED_DOMAINS,
  FIELD_PROPS_FEDERATION_NSFW,
} from '../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../utils/input-statuses';
import { ServerStatusContext } from '../../utils/server-status-context';
import { useDraftFields } from '../../utils/useDraft';
import { useListSetting } from '../../utils/useListSetting';
import { useSubmitStatus } from '../../utils/useSubmitStatus';
import styles from './config-federation.module.scss';

const { Federation: Text } = Localization.Admin;

const parseUrl = (url: string) => {
  try {
    return new URL(url);
  } catch {
    return null;
  }
};

export type FederationInfoModalProps = {
  cancelPressed: () => void;
  okPressed: () => void;
};

const FederationInfoModal: FC<FederationInfoModalProps> = ({ cancelPressed, okPressed }) => {
  const { t } = useTranslation();
  return (
    <Modal
      width={560}
      title={t(Text.enableTitle)}
      open
      onCancel={cancelPressed}
      footer={
        <>
          <Button onClick={cancelPressed}>{t(Text.enableCancel)}</Button>
          <Button type="primary" onClick={okPressed}>
            {t(Text.enableOk)}
          </Button>
        </>
      }
    >
      <p>
        <Translation
          translationKey={Text.enableIntro}
          defaultText="Your server will join the Fediverse, an open network of independent servers like yours."
        />
      </p>
      <h3>{t(Text.enableKnow)}</h3>
      <ul>
        {[Text.enableUrl, Text.enablePermanent, Text.enablePrivate, Text.enableBugs].map(key => (
          <li key={key}>{t(key)}</li>
        ))}
      </ul>
    </Modal>
  );
};

const ConfigFederation = () => {
  const { t } = useTranslation();
  const [isInfoModalOpen, setIsInfoModalOpen] = useState(false);
  const [enabledStatus, setEnabledStatus] = useSubmitStatus();
  const { serverConfig, setFieldInConfigState } = useContext(ServerStatusContext) || {};

  const { federation, yp, instanceDetails } = serverConfig;
  const {
    enabled,
    isPrivate,
    username,
    goLiveMessage,
    showEngagement,
    enableQuotes,
    hideFollowersTab,
  } = federation;
  const { instanceUrl } = yp;
  const { nsfw } = instanceDetails;
  const [formDataValues, setFormDataValues] = useDraftFields<Record<string, any>>({
    isPrivate,
    username,
    goLiveMessage,
    showEngagement,
    enableQuotes,
    hideFollowersTab,
    nsfw,
    instanceUrl,
  });

  const blocked = useListSetting({
    apiPath: API_FEDERATION_BLOCKED_DOMAINS,
    fieldName: 'blockedDomains',
    path: 'federation',
    values: federation.blockedDomains,
  });

  const handleFieldChange = ({ fieldName, value }: UpdateArgs) => {
    setFormDataValues({ ...formDataValues, [fieldName]: value });
  };

  const handleUsernameChange = ({ value }: UpdateArgs) =>
    handleFieldChange({ fieldName: 'username', value: value.replace(/\W/g, '') });

  const saveEnabled = async (value: boolean) => {
    setEnabledStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: FIELD_PROPS_ENABLE_FEDERATION.apiPath,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({
          fieldName: 'enabled',
          value,
          path: FIELD_PROPS_ENABLE_FEDERATION.configPath,
        });
        setEnabledStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => setEnabledStatus(STATUS_ERROR, message),
    });
  };

  // Social features cannot work without a secure address, so they go off with it.
  const handleSubmitInstanceUrl = () => {
    if (!formDataValues.instanceUrl.startsWith('https://')) {
      saveEnabled(false);
    }
  };

  const parsedUrl = parseUrl(instanceUrl);
  const isSecure = parsedUrl?.protocol === 'https:';
  const hasInvalidPort = !!parsedUrl && !['', '443'].includes(parsedUrl.port);
  const handle = parsedUrl && formDataValues.username && `@${username}@${parsedUrl.host}`;

  return (
    <>
      <PageHeader
        title={t(Text.title)}
        description={
          <Translation
            translationKey={Text.description}
            defaultText="Let people follow your stream from Mastodon and other Fediverse services."
          />
        }
      />
      {!isSecure && (
        <Panel>
          <Alert title={t(Text.urlNeeded)} type="warning" showIcon />
          <TextFieldWithSubmit
            fieldName="instanceUrl"
            {...TEXTFIELD_PROPS_FEDERATION_INSTANCE_URL}
            value={formDataValues.instanceUrl}
            initialValue={yp.instanceUrl}
            type={TEXTFIELD_TYPE_URL}
            onChange={handleFieldChange}
            onSubmit={handleSubmitInstanceUrl}
            required
          />
        </Panel>
      )}
      <Panel title={t(Text.accountTitle)}>
        {hasInvalidPort && <Alert title={t(Text.portWarning)} type="warning" showIcon />}
        <ToggleSwitch
          fieldName="enabled"
          {...FIELD_PROPS_ENABLE_FEDERATION}
          checked={enabled || isInfoModalOpen}
          disabled={!enabled && (hasInvalidPort || !isSecure)}
          status={enabledStatus}
          onChange={value => (value ? setIsInfoModalOpen(true) : saveEnabled(false))}
        />
        {enabled && handle && (
          <Field label={t(Text.handle)}>
            <div className={styles.handle}>
              <code>{handle}</code>
              <CopyButton value={handle} label={t(Text.copyHandle)} iconOnly variant="plain" />
            </div>
          </Field>
        )}
        <TextFieldWithSubmit
          required
          fieldName="username"
          type={TEXTFIELD_TYPE_TEXT}
          {...TEXTFIELD_PROPS_FEDERATION_DEFAULT_USER}
          value={formDataValues.username}
          initialValue={username}
          onChange={handleUsernameChange}
          disabled={!enabled}
        />
        <TextFieldWithSubmit
          fieldName="goLiveMessage"
          {...TEXTFIELD_PROPS_FEDERATION_LIVE_MESSAGE}
          type={TEXTFIELD_TYPE_TEXTAREA}
          value={formDataValues.goLiveMessage}
          initialValue={goLiveMessage}
          onChange={handleFieldChange}
          disabled={!enabled}
        />
      </Panel>
      <Panel title={t(Text.privacyTitle)}>
        <ToggleSwitch
          fieldName="isPrivate"
          {...FIELD_PROPS_FEDERATION_IS_PRIVATE}
          checked={formDataValues.isPrivate}
          disabled={!enabled}
        />
        <ToggleSwitch
          fieldName="showEngagement"
          {...FIELD_PROPS_SHOW_FEDERATION_ENGAGEMENT}
          checked={formDataValues.showEngagement}
          disabled={!enabled}
        />
        <ToggleSwitch
          fieldName="enableQuotes"
          {...FIELD_PROPS_FEDERATION_ENABLE_QUOTES}
          checked={formDataValues.enableQuotes}
          disabled={!enabled}
        />
        <ToggleSwitch
          fieldName="hideFollowersTab"
          {...FIELD_PROPS_FEDERATION_HIDE_FOLLOWERS}
          checked={formDataValues.hideFollowersTab}
          disabled={!enabled}
        />
        <ToggleSwitch
          fieldName="nsfw"
          useSubmit
          {...FIELD_PROPS_FEDERATION_NSFW}
          checked={formDataValues.nsfw}
          disabled={hasInvalidPort || !instanceUrl}
        />
      </Panel>
      <EditValueArray
        title={t(Text.blockedTitle)}
        description={t(Text.blockedDescription)}
        placeholder={t(Text.blockedPlaceholder)}
        {...blocked}
        // A pasted address is reduced to its host.
        handleCreateString={value => blocked.handleCreateString(parseUrl(value)?.host || value)}
      />
      {isInfoModalOpen && (
        <FederationInfoModal
          cancelPressed={() => setIsInfoModalOpen(false)}
          okPressed={() => {
            setIsInfoModalOpen(false);
            saveEnabled(true);
          }}
        />
      )}
    </>
  );
};

ConfigFederation.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};

export default ConfigFederation;
