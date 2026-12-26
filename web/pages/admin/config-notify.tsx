import { Alert } from 'antd';
import { ReactElement, useContext, useEffect, useState } from 'react';
import { useTranslation } from '../../utils/i18n';

import { DiscordNotify } from '../../components/admin/notification/discord';
import { BrowserNotify } from '../../components/admin/notification/browser';
import { PageHeader, Panel } from '../../components/admin/ui/AdminPage';
import { LinkButton } from '../../components/admin/ui/LinkButton';
import {
  TextFieldWithSubmit,
  TEXTFIELD_TYPE_URL,
} from '../../components/admin/TextFieldWithSubmit';
import { AdminLayout } from '../../components/layouts/AdminLayout';
import StatusDot from '../../components/arc/status-dot/status-dot';
import { Translation } from '../../components/ui/Translation/Translation';
import { TEXTFIELD_PROPS_INSTANCE_URL } from '../../utils/config-constants';
import { ServerStatusContext } from '../../utils/server-status-context';
import { Localization } from '../../types/localization';

const { Notifications: Text } = Localization.Admin;

export default function ConfigNotify() {
  const { t } = useTranslation();
  const { serverConfig } = useContext(ServerStatusContext) || {};
  const { yp, federation } = serverConfig;
  const [instanceUrl, setInstanceUrl] = useState(yp.instanceUrl);
  const isReady = yp.instanceUrl !== '';

  useEffect(() => {
    setInstanceUrl(yp.instanceUrl);
  }, [yp.instanceUrl]);

  return (
    <>
      <PageHeader
        title={t(Text.title)}
        description={
          <Translation
            translationKey={Text.description}
            defaultText="Tell people when you go live."
          />
        }
      />
      {!isReady && (
        <Panel>
          <Alert title={t(Text.urlNeeded)} type="warning" showIcon />
          <TextFieldWithSubmit
            fieldName="instanceUrl"
            {...TEXTFIELD_PROPS_INSTANCE_URL}
            value={instanceUrl}
            initialValue={yp.instanceUrl}
            type={TEXTFIELD_TYPE_URL}
            onChange={({ value }) => setInstanceUrl(value)}
            required
          />
        </Panel>
      )}
      <BrowserNotify disabled={!isReady} />
      <DiscordNotify disabled={!isReady} />
      <Panel
        title={t(Text.fediverseTitle)}
        description={t(Text.fediverseDescription)}
        actions={<LinkButton href="/admin/config-federation/">{t(Text.configure)}</LinkButton>}
      >
        <StatusDot
          status={federation.enabled ? 'online' : 'offline'}
          label={t(federation.enabled ? Text.enabled : Text.disabled)}
        />
      </Panel>
      <Panel
        title={t(Text.customTitle)}
        description={t(Text.customDescription)}
        actions={<LinkButton href="/admin/webhooks/">{t(Text.customAction)}</LinkButton>}
      />
    </>
  );
}

ConfigNotify.getLayout = function getLayout(page: ReactElement) {
  return <AdminLayout page={page} />;
};
