// EDIT CUSTOM DETAILS ON YOUR PAGE
import { useContext } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { API_CUSTOM_CONTENT } from '../../../../utils/config-constants';
import { Localization } from '../../../../types/localization';
import { Translation } from '../../../ui/Translation/Translation';
import { Panel } from '../../ui/AdminPage';
import { CodeSetting } from '../../ui/CodeSetting';

// eslint-disable-next-line react/function-component-definition
export default function EditPageContent() {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};

  return (
    <Panel
      title={t(Localization.Admin.PageContent.title)}
      description={
        <Translation
          translationKey={Localization.Admin.PageContent.description}
          defaultText="Everything below the video. Write it in Markdown."
        />
      }
    >
      <CodeSetting
        label={t(Localization.Admin.PageContent.title)}
        language="markdown"
        height="20rem"
        placeholder={t(Localization.Admin.PageContent.placeholder)}
        apiPath={API_CUSTOM_CONTENT}
        fieldName="extraPageContent"
        initialValue={serverConfig.instanceDetails.extraPageContent}
      />
    </Panel>
  );
}
