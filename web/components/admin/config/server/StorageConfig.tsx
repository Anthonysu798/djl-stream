import { useTranslation } from '../../../../utils/i18n';
import { Localization } from '../../../../types/localization';
import { Translation } from '../../../ui/Translation/Translation';
import { Panel } from '../../ui/AdminPage';
import EditStorage from './EditStorage';

// eslint-disable-next-line react/function-component-definition
export default function ConfigStorageInfo() {
  const { t } = useTranslation();
  return (
    <Panel
      title={t(Localization.Admin.Storage.title)}
      description={
        <Translation
          translationKey={Localization.Admin.Storage.description}
          defaultText="Serve live video from a storage provider instead of this server."
        />
      }
    >
      <EditStorage />
    </Panel>
  );
}
