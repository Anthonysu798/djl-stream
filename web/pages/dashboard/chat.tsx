import { ChatPage } from '../../components/platform/creator/ChatPage';
import { dashboardLayout } from '../../components/platform/creator/DashboardFrame';

export default function DashboardChatPage() {
  return <ChatPage />;
}

DashboardChatPage.getLayout = dashboardLayout;
