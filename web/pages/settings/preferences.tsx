import { ReactElement } from 'react';
import { PreferenceSettings } from '../../components/platform/account/settings/PreferenceSettings';
import { SettingsFrame } from '../../components/platform/account/settings/SettingsFrame';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';

export default function PreferencesPage() {
  return (
    <SettingsFrame>
      <PreferenceSettings />
    </SettingsFrame>
  );
}

PreferencesPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
