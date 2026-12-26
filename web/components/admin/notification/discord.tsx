import { FC } from 'react';
import { useTranslation } from '../../../utils/i18n';
import { DISCORD_CONFIG_FIELDS } from '../../../utils/config-constants';
import { Localization } from '../../../types/localization';
import { Translation } from '../../ui/Translation/Translation';
import { ChannelSettings } from './ChannelSettings';

export const DiscordNotify: FC<{ disabled?: boolean }> = ({ disabled }) => {
  const { t } = useTranslation();
  return (
    <ChannelSettings
      channel="discord"
      title={t(Localization.Admin.Notifications.discordTitle)}
      description={
        <Translation
          translationKey={Localization.Admin.Notifications.discordDescription}
          defaultText="Posts to a channel each time you go live."
        />
      }
      enableLabel={t(Localization.Admin.Notifications.discordEnable)}
      fields={[DISCORD_CONFIG_FIELDS.webhookUrl, DISCORD_CONFIG_FIELDS.goLiveMessage]}
      disabled={disabled}
    />
  );
};
