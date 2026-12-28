import { ReactElement } from 'react';
import { AdminLayout } from '../../../components/layouts/AdminLayout';
import { AnnouncementsPage } from '../../../components/admin/platform/AnnouncementsPage';

export default function PlatformAnnouncementsAdmin() {
  return <AnnouncementsPage />;
}

PlatformAnnouncementsAdmin.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
