import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { SettingsPage } from '../../../components/admin/platform/SettingsPage';

export default function PlatformSettingsAdmin() {
  return <SettingsPage />;
}

PlatformSettingsAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
