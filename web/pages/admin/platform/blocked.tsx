import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { BlockedPage } from '../../../components/admin/platform/BlockedPage';

export default function PlatformBlockedAdmin() {
  return <BlockedPage />;
}

PlatformBlockedAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
