import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { RecordsPage } from '../../../components/admin/platform/RecordsPage';

export default function PlatformRecordsAdmin() {
  return <RecordsPage />;
}

PlatformRecordsAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
