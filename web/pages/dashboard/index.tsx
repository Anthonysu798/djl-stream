import { dashboardLayout } from '../../components/platform/creator/DashboardFrame';
import { StreamPage } from '../../components/platform/creator/StreamPage';

export default function DashboardPage() {
  return <StreamPage />;
}

DashboardPage.getLayout = dashboardLayout;
