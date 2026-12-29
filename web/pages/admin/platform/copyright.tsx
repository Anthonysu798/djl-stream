import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { CopyrightPage } from '../../../components/admin/platform/CopyrightPage';

export default function PlatformCopyrightAdmin() {
  return <CopyrightPage />;
}

PlatformCopyrightAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
