import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { ReportsPage } from '../../../components/admin/platform/ReportsPage';

export default function PlatformReportsAdmin() {
  return <ReportsPage />;
}

PlatformReportsAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
