import { FC, useEffect, useState } from 'react';
import { Alert, Button, message } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { Plugin } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { authGateSettingsUrl, fetchData } from '../../../utils/apis';
import { Panel } from '../ui/AdminPage';
import { ChoiceCards } from '../ui/ChoiceCards';
import { PluginsSkeleton } from './PluginsList';
import s from './PluginDetail.module.scss';

const { Plugins: P } = Localization.Admin;

type AuthGateAccessMode = 'website-only' | 'website-and-stream' | 'website-stream-and-status';

type AuthGateSettings = {
  accessMode: AuthGateAccessMode;
};

export const AuthGateSettingsForm: FC<{ plugin: Plugin }> = ({ plugin }) => {
  const { t } = useTranslation();
  const [settings, setSettings] = useState<AuthGateSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    fetchData(authGateSettingsUrl(plugin.slug))
      .then(values => {
        if (!cancelled) setSettings(values);
      })
      .catch(() => {
        if (!cancelled) setError(t(P.authSettingsLoadError));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [plugin.slug]);

  const save = async () => {
    setSaving(true);
    setError(null);
    try {
      await fetchData(authGateSettingsUrl(plugin.slug), { method: 'POST', data: settings });
      message.success(t(P.authSettingsSaved));
    } catch (e: unknown) {
      const errorMessage = e instanceof Error ? e.message : t(P.authSettingsSaveError);
      setError(errorMessage);
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <PluginsSkeleton />;

  return (
    <Panel title={t(P.authSettingsAccessMode)} description={t(P.authSettingsDescription)}>
      {error && <Alert type="error" showIcon title={error} className={s.error} />}
      <ChoiceCards<AuthGateAccessMode>
        label={t(P.authSettingsAccessMode)}
        value={settings?.accessMode}
        onChange={accessMode => setSettings({ ...settings, accessMode })}
        choices={[
          {
            value: 'website-only',
            label: t(P.authSettingsWebsiteOnly),
            description: t(P.authSettingsWebsiteOnlyDescription),
          },
          {
            value: 'website-and-stream',
            label: t(P.authSettingsWebsiteAndStream),
            description: t(P.authSettingsWebsiteAndStreamDescription),
          },
          {
            value: 'website-stream-and-status',
            label: t(P.authSettingsWebsiteStreamAndStatus),
            description: t(P.authSettingsWebsiteStreamAndStatusDescription),
          },
        ]}
      />
      <div className={s.actions}>
        <Button type="primary" loading={saving} disabled={!settings} onClick={save}>
          {t(P.authSettingsSave)}
        </Button>
      </div>
    </Panel>
  );
};
