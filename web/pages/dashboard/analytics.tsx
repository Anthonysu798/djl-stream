import { AnalyticsPage } from '../../components/platform/creator/AnalyticsPage';
import { dashboardLayout } from '../../components/platform/creator/DashboardFrame';

export default function DashboardAnalyticsPage() {
  return <AnalyticsPage />;
}

DashboardAnalyticsPage.getLayout = dashboardLayout;
