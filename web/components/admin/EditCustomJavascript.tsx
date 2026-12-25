import { useContext, FC } from 'react';
import { useTranslation } from '../../utils/i18n';
import { ServerStatusContext } from '../../utils/server-status-context';
import { API_CUSTOM_JAVASCRIPT } from '../../utils/config-constants';
import { Localization } from '../../types/localization';
import { Translation } from '../ui/Translation/Translation';
import { Panel } from './ui/AdminPage';
import { CodeSetting } from './ui/CodeSetting';

// eslint-disable-next-line import/prefer-default-export
export const EditCustomJavascript: FC = () => {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};

  return (
    <Panel
      title={t(Localization.Admin.CustomScript.title)}
      description={
        <Translation
          translationKey={Localization.Admin.CustomScript.description}
          defaultText="Runs on your viewer page. Write plain JavaScript, without HTML or script tags."
        />
      }
    >
      <CodeSetting
        label={t(Localization.Admin.CustomScript.title)}
        language="javascript"
        height="22rem"
        placeholder="console.log()"
        apiPath={API_CUSTOM_JAVASCRIPT}
        fieldName="customJavascript"
        initialValue={serverConfig.instanceDetails.customJavascript}
      />
    </Panel>
  );
};
