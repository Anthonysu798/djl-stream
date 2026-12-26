import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { CategoriesPage } from '../../../components/admin/platform/CategoriesPage';

export default function PlatformCategoriesAdmin() {
  return <CategoriesPage />;
}

PlatformCategoriesAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
