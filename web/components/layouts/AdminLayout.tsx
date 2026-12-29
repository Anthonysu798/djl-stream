import { FC, ReactElement } from 'react';
import ServerStatusProvider from '../../utils/server-status-context';
import AlertMessageProvider from '../../utils/alert-message-context';
import PluginsProvider from '../../utils/plugins-context';
import { useTranslation } from '../../utils/useTranslation';
import { Localization } from '../../types/localization';
import { useApplyUiTheme } from '../theme/uiTheme';
import { useApplyTextDirection } from '../theme/useTextDirection';
import { MainLayout } from '../admin/MainLayout';
import { ToastStack, ToastStackProvider } from '../arc/toast-stack/toast-stack';

const { Toast } = Localization.Admin;

type AdminLayoutProps = {
  page: ReactElement;
};

export const AdminLayout: FC<AdminLayoutProps> = ({ page }) => {
  useApplyUiTheme();
  useApplyTextDirection();
  const { t } = useTranslation();
  return (
    <>
      <ToastStackProvider>
        <ServerStatusProvider>
          <AlertMessageProvider>
            <PluginsProvider>
              <MainLayout>{page}</MainLayout>
            </PluginsProvider>
          </AlertMessageProvider>
        </ServerStatusProvider>
        <ToastStack
          label={t(Toast.region)}
          dismissLabel={t(Toast.dismiss)}
          typeLabels={{
            success: t(Toast.success),
            info: t(Toast.info),
            warning: t(Toast.warning),
            error: t(Toast.error),
            loading: t(Toast.loading),
          }}
        />
      </ToastStackProvider>
    </>
  );
};
