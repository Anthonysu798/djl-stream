import { SetupPage } from '../../components/platform/creator/SetupPage';
import { dashboardLayout } from '../../components/platform/creator/DashboardFrame';

export default function DashboardSetupPage() {
  return <SetupPage />;
}

DashboardSetupPage.getLayout = dashboardLayout;
