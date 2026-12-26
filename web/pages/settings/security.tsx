import { ReactElement } from 'react';
import { SecuritySettings } from '../../components/platform/account/settings/SecuritySettings';
import { SettingsFrame } from '../../components/platform/account/settings/SettingsFrame';
import { PlatformLayout } from '../../components/platform/Shell/PlatformLayout';

export default function SecurityPage() {
  return (
    <SettingsFrame>
      <SecuritySettings />
    </SettingsFrame>
  );
}

SecurityPage.getLayout = function getLayout(page: ReactElement) {
  return <PlatformLayout>{page}</PlatformLayout>;
};
