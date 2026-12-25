import { CommunityPage } from '../../components/platform/creator/CommunityPage';
import { dashboardLayout } from '../../components/platform/creator/DashboardFrame';

export default function DashboardCommunityPage() {
  return <CommunityPage />;
}

DashboardCommunityPage.getLayout = dashboardLayout;
