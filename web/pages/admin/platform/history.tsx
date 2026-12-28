import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { HistoryPage } from '../../../components/admin/platform/HistoryPage';

export default function PlatformHistoryAdmin() {
  return <HistoryPage />;
}

PlatformHistoryAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
