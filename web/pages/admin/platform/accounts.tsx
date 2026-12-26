import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { AccountsPage } from '../../../components/admin/platform/AccountsPage';

export default function PlatformAccountsAdmin() {
  return <AccountsPage />;
}

PlatformAccountsAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
