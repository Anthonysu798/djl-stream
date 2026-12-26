import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { BROWSER_PUSH_CONFIG_FIELDS } from '../../../utils/config-constants';
import { Localization } from '../../../types/localization';
import { ChannelSettings } from './ChannelSettings';

export const BrowserNotify: FC<{ disabled?: boolean }> = ({ disabled }) => {
  const { t } = useTranslation();
  return (
    <ChannelSettings
      channel="browser"
      title={t(Localization.Admin.Notifications.browserTitle)}
      description={t(Localization.Admin.Notifications.browserDescription)}
      enableLabel={t(Localization.Admin.Notifications.browserEnable)}
      fields={[BROWSER_PUSH_CONFIG_FIELDS.goLiveMessage]}
      disabled={disabled}
    />
  );
};
