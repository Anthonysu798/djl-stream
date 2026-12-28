import { useContext } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import {
  TEXTFIELD_TYPE_NUMBER,
  TEXTFIELD_TYPE_PASSWORD,
  TEXTFIELD_TYPE_TEXT,
  TEXTFIELD_TYPE_URL,
} from '../../TextField';
import { TextFieldWithSubmit } from '../../TextFieldWithSubmit';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { AlertMessageContext } from '../../../../utils/alert-message-context';
import {
  TEXTFIELD_PROPS_FFMPEG,
  TEXTFIELD_PROPS_RTMP_PORT,
  TEXTFIELD_PROPS_SOCKET_HOST_OVERRIDE,
  TEXTFIELD_PROPS_ADMIN_PASSWORD,
  TEXTFIELD_PROPS_WEB_PORT,
  TEXTFIELD_PROPS_VIDEO_SERVING_ENDPOINT,
  TEXTFIELD_PROPS_RTMP_ADDRESS,
} from '../../../../utils/config-constants';
import { UpdateArgs } from '../../../../types/config-section';
import { Localization } from '../../../../types/localization';
import { useDraftFields } from '../../../../utils/useDraft';
import { ResetYP } from '../../ResetYP';
import { Panel } from '../../ui/AdminPage';
import { Disclosure } from '../../ui/Disclosure';

// An IPv4 or IPv6 address, or a host name. The server only finds out that it
// cannot listen on anything else when it next starts.
const LISTEN_ADDRESS = /^(\[?[0-9a-f:.]+\]?|[a-z0-9]([a-z0-9.-]*[a-z0-9])?)$/i;

// eslint-disable-next-line react/function-component-definition
export default function ServerConfig() {
  const { t } = useTranslation();
  const serverStatusData = useContext(ServerStatusContext);
  const { setMessage } = useContext(AlertMessageContext);

  const { serverConfig } = serverStatusData || {};

  const {
    ffmpegPath,
    rtmpServerPort,
    webServerPort,
    yp,
    socketHostOverride,
    videoServingEndpoint,
    rtmpServerAddress,
  } = serverConfig;

  const [formDataValues, setFormDataValues] = useDraftFields<Record<string, any>>({
    ffmpegPath,
    rtmpServerPort,
    webServerPort,
    socketHostOverride,
    videoServingEndpoint,
    rtmpServerAddress,
  });

  const handleFieldChange = ({ fieldName, value }: UpdateArgs) => {
    setFormDataValues({
      ...formDataValues,
      [fieldName]: value,
    });
  };

  const showConfigurationRestartMessage = () => {
    setMessage(t(Localization.Admin.Server.restartNeeded));
  };

  const handlePasswordChange = () => {
    serverStatusData.setFieldInConfigState({
      fieldName: 'adminPasswordIsDefault',
      value: false,
    });
    setMessage(t(Localization.Admin.Server.passwordChangedHere));
  };

  const showFfmpegChangeMessage = () => {
    if (serverStatusData.online) {
      setMessage(t(Localization.Admin.Server.ffmpegNextStream));
    }
  };

  return (
    <>
      <Panel
        title={t(Localization.Admin.Server.accessTitle)}
        description={t(Localization.Admin.Server.accessDescription)}
      >
        <TextFieldWithSubmit
          fieldName="adminPassword"
          {...TEXTFIELD_PROPS_ADMIN_PASSWORD}
          value={formDataValues.adminPassword}
          type={TEXTFIELD_TYPE_PASSWORD}
          // The server refuses it as well.
          validate={password =>
            [...password.trim()].length < 8
              ? t(Localization.Admin.PrivateStream.passwordShort)
              : undefined
          }
          onChange={handleFieldChange}
          onSubmit={handlePasswordChange}
        />
      </Panel>
      <Panel
        title={t(Localization.Admin.Server.broadcastTitle)}
        description={t(Localization.Admin.Server.broadcastDescription)}
      >
        <TextFieldWithSubmit
          fieldName="ffmpegPath"
          {...TEXTFIELD_PROPS_FFMPEG}
          value={formDataValues.ffmpegPath}
          initialValue={ffmpegPath}
          onChange={handleFieldChange}
          onSubmit={showFfmpegChangeMessage}
        />
        <TextFieldWithSubmit
          fieldName="webServerPort"
          {...TEXTFIELD_PROPS_WEB_PORT}
          value={formDataValues.webServerPort}
          initialValue={webServerPort}
          type={TEXTFIELD_TYPE_NUMBER}
          onChange={handleFieldChange}
          onSubmit={showConfigurationRestartMessage}
        />
        <TextFieldWithSubmit
          fieldName="rtmpServerPort"
          {...TEXTFIELD_PROPS_RTMP_PORT}
          value={formDataValues.rtmpServerPort}
          initialValue={rtmpServerPort}
          type={TEXTFIELD_TYPE_NUMBER}
          onChange={handleFieldChange}
          onSubmit={showConfigurationRestartMessage}
        />
        <TextFieldWithSubmit
          fieldName="rtmpServerAddress"
          {...TEXTFIELD_PROPS_RTMP_ADDRESS}
          value={formDataValues.rtmpServerAddress}
          initialValue={rtmpServerAddress}
          validate={value =>
            LISTEN_ADDRESS.test(value) ? undefined : t(Localization.Admin.Server.addressInvalid)
          }
          type={TEXTFIELD_TYPE_TEXT}
          onChange={handleFieldChange}
          onSubmit={showConfigurationRestartMessage}
        />
      </Panel>
      <Disclosure
        title={t(Localization.Admin.Server.advanced)}
        description={t(Localization.Admin.Server.advancedDescription)}
      >
        <TextFieldWithSubmit
          fieldName="socketHostOverride"
          {...TEXTFIELD_PROPS_SOCKET_HOST_OVERRIDE}
          value={formDataValues.socketHostOverride}
          initialValue={socketHostOverride || ''}
          type={TEXTFIELD_TYPE_URL}
          onChange={handleFieldChange}
        />
        <TextFieldWithSubmit
          fieldName="videoServingEndpoint"
          {...TEXTFIELD_PROPS_VIDEO_SERVING_ENDPOINT}
          value={formDataValues.videoServingEndpoint}
          initialValue={videoServingEndpoint || ''}
          type={TEXTFIELD_TYPE_URL}
          onChange={handleFieldChange}
        />
        {yp.enabled && <ResetYP />}
      </Disclosure>
    </>
  );
}
