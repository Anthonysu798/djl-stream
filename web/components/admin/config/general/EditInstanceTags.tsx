import { useContext } from 'react';
import { useTranslation } from '../../../../utils/i18n';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { FIELD_PROPS_TAGS } from '../../../../utils/config-constants';
import { useListSetting } from '../../../../utils/useListSetting';
import { Localization } from '../../../../types/localization';
import { EditValueArray } from '../../EditValueArray';

// eslint-disable-next-line react/function-component-definition
export default function EditInstanceTags() {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};
  const { apiPath, maxLength, configPath } = FIELD_PROPS_TAGS;
  const tags = useListSetting({
    apiPath,
    fieldName: 'tags',
    path: configPath,
    values: serverConfig.instanceDetails.tags,
  });

  return (
    <EditValueArray
      title={t(Localization.Admin.Tags.title)}
      description={t(Localization.Admin.Tags.description)}
      placeholder={t(Localization.Admin.Tags.placeholder)}
      maxLength={maxLength}
      {...tags}
    />
  );
}
