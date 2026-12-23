import { useContext, FC } from 'react';
import { useTranslation } from 'next-export-i18n';
import { ServerStatusContext } from '../../utils/server-status-context';
import { API_CUSTOM_CSS_STYLES } from '../../utils/config-constants';
import { Localization } from '../../types/localization';
import { Translation } from '../ui/Translation/Translation';
import { Panel } from './ui/AdminPage';
import { CodeSetting } from './ui/CodeSetting';

// eslint-disable-next-line import/prefer-default-export
export const EditCustomStyles: FC = () => {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};

  return (
    <Panel
      title={t(Localization.Admin.CustomStyles.title)}
      description={
        <Translation
          translationKey={Localization.Admin.CustomStyles.description}
          defaultText="Loaded after the page's own styles, as plain CSS."
        />
      }
    >
      <CodeSetting
        label={t(Localization.Admin.CustomStyles.title)}
        language="css"
        placeholder=".header { }"
        apiPath={API_CUSTOM_CSS_STYLES}
        fieldName="customStyles"
        initialValue={serverConfig.instanceDetails.customStyles}
      />
    </Panel>
  );
};
