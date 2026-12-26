import { ReactElement } from 'react';
import { ProfileSettings } from '../../components/platform/account/settings/ProfileSettings';
import { SettingsFrame } from '../../components/platform/account/settings/SettingsFrame';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';

export default function ProfilePage() {
  return (
    <SettingsFrame>
      <ProfileSettings />
    </SettingsFrame>
  );
}

ProfilePage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
