import { ReactElement, useContext } from 'react';
import { useTranslation } from 'next-export-i18n';
import { TEXTFIELD_TYPE_TEXTAREA } from '../../components/admin/TextField';
import { TextFieldWithSubmit } from '../../components/admin/TextFieldWithSubmit';
import { ToggleSwitch } from '../../components/admin/ToggleSwitch';
import { EditValueArray } from '../../components/admin/EditValueArray';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { createInputStatus, STATUS_WARNING } from '../../utils/input-statuses';
import { useDraftFields } from '../../utils/useDraft';
import { useListSetting } from '../../utils/useListSetting';
import { UpdateArgs } from '../../types/config-section';
import { Localization } from '../../types/localization';
import {
  API_CHAT_BLOCKED_WORDS,
  API_CHAT_FORBIDDEN_USERNAMES,
  API_CHAT_SUGGESTED_USERNAMES,
  FIELD_PROPS_CHAT_JOIN_MESSAGES_ENABLED,
  FIELD_PROPS_ENABLE_CHAT_SLUR_FILTER,
  CHAT_ESTABLISHED_USER_MODE,
  FIELD_PROPS_DISABLE_CHAT,
  FIELD_PROPS_CHAT_REQUIRE_AUTHENTICATION,
  TEXTFIELD_PROPS_SERVER_WELCOME_MESSAGE,
  FIELD_PROPS_ENABLE_SPAM_PROTECTION,
} from '../../utils/config-constants';
import { ServerStatusContext } from '../../utils/server-status-context';
import { AdminLayout } from '../../components/layouts/AdminLayout';

const { ChatSettings: Text } = Localization.Admin;

// The server falls back to generated names below this many.
const MIN_SUGGESTED_USERNAMES = 10;

export default function ConfigChat() {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};

  const {
    chatDisabled,
    chatJoinMessagesEnabled,
    forbiddenUsernames,
    blockedWords,
    instanceDetails,
    suggestedUsernames,
    chatEstablishedUserMode,
    chatSpamProtectionEnabled,
    chatSlurFilterEnabled,
    chatRequireAuthentication,
  } = serverConfig;
  const { welcomeMessage } = instanceDetails;
  const [formDataValues, setFormDataValues] = useDraftFields<Record<string, any>>({
    chatDisabled,
    chatJoinMessagesEnabled,
    welcomeMessage,
    chatEstablishedUserMode,
    chatSpamProtectionEnabled,
    chatSlurFilterEnabled,
    chatRequireAuthentication,
  });

  const forbidden = useListSetting({
    apiPath: API_CHAT_FORBIDDEN_USERNAMES,
    fieldName: 'forbiddenUsernames',
    values: forbiddenUsernames,
  });
  const blocked = useListSetting({
    apiPath: API_CHAT_BLOCKED_WORDS,
    fieldName: 'blockedWords',
    values: blockedWords,
  });
  const suggested = useListSetting({
    apiPath: API_CHAT_SUGGESTED_USERNAMES,
    fieldName: 'suggestedUsernames',
    values: suggestedUsernames,
  });

  const handleFieldChange = ({ fieldName, value }: UpdateArgs) => {
    setFormDataValues({
      ...formDataValues,
      [fieldName]: value,
    });
  };

  function handleChatDisableChange(disabled: boolean) {
    handleFieldChange({ fieldName: 'chatDisabled', value: !disabled });
  }

  function handleChatJoinMessagesEnabledChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'chatJoinMessagesEnabled', value: enabled });
  }

  function handleEstablishedUserModeChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'chatEstablishedUserMode', value: enabled });
  }

  function handleChatSpamProtectionChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'chatSpamProtectionEnabled', value: enabled });
  }

  function handleChatSlurFilterChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'chatSlurFilterEnabled', value: enabled });
  }

  function handleChatRequireAuthenticationChange(enabled: boolean) {
    handleFieldChange({ fieldName: 'chatRequireAuthentication', value: enabled });
  }

  const suggestedCount = suggested.values.length;

  return (
    <>
      <PageHeader title={t(Text.title)} description={t(Text.description)} />
      <Panel title={t(Text.generalTitle)}>
        <ToggleSwitch
          fieldName="chatDisabled"
          {...FIELD_PROPS_DISABLE_CHAT}
          checked={!formDataValues.chatDisabled}
          reversed
          onChange={handleChatDisableChange}
        />
        <ToggleSwitch
          fieldName="chatJoinMessagesEnabled"
          {...FIELD_PROPS_CHAT_JOIN_MESSAGES_ENABLED}
          checked={formDataValues.chatJoinMessagesEnabled}
          onChange={handleChatJoinMessagesEnabledChange}
        />
        <TextFieldWithSubmit
          fieldName="welcomeMessage"
          {...TEXTFIELD_PROPS_SERVER_WELCOME_MESSAGE}
          type={TEXTFIELD_TYPE_TEXTAREA}
          value={formDataValues.welcomeMessage}
          initialValue={welcomeMessage}
          onChange={handleFieldChange}
        />
      </Panel>
      <Panel title={t(Text.moderationTitle)} description={t(Text.moderationDescription)}>
        <ToggleSwitch
          fieldName="chatSpamProtectionEnabled"
          {...FIELD_PROPS_ENABLE_SPAM_PROTECTION}
          checked={formDataValues.chatSpamProtectionEnabled}
          onChange={handleChatSpamProtectionChange}
        />
        <ToggleSwitch
          fieldName="chatSlurFilterEnabled"
          {...FIELD_PROPS_ENABLE_CHAT_SLUR_FILTER}
          checked={formDataValues.chatSlurFilterEnabled}
          onChange={handleChatSlurFilterChange}
        />
        <ToggleSwitch
          fieldName="chatEstablishedUserMode"
          {...CHAT_ESTABLISHED_USER_MODE}
          checked={formDataValues.chatEstablishedUserMode}
          onChange={handleEstablishedUserModeChange}
        />
        <ToggleSwitch
          fieldName="chatRequireAuthentication"
          {...FIELD_PROPS_CHAT_REQUIRE_AUTHENTICATION}
          checked={formDataValues.chatRequireAuthentication}
          onChange={handleChatRequireAuthenticationChange}
        />
      </Panel>
      <EditValueArray
        title={t(Text.blockedTitle)}
        description={t(Text.blockedDescription)}
        placeholder={t(Text.blockedPlaceholder)}
        {...blocked}
      />
      <EditValueArray
        title={t(Text.forbiddenTitle)}
        description={t(Text.forbiddenDescription)}
        placeholder={t(Text.forbiddenPlaceholder)}
        {...forbidden}
      />
      <EditValueArray
        title={t(Text.suggestedTitle)}
        description={t(Text.suggestedDescription)}
        placeholder={t(Text.suggestedPlaceholder)}
        continuousStatusMessage={
          suggestedCount > 0 && suggestedCount < MIN_SUGGESTED_USERNAMES
            ? createInputStatus(STATUS_WARNING, t(Text.suggestedTooFew))
            : null
        }
        {...suggested}
      />
    </>
  );
}

ConfigChat.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
