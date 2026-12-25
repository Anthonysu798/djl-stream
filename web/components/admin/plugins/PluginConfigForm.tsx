import { FC, useEffect, useState } from 'react';
import { Alert, Button, Form, Input, InputNumber, Switch, message } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { Plugin } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { fetchData, pluginConfigUrl } from '../../../utils/apis';
import { useUnsavedChanges } from '../../../utils/unsavedChanges';
import { EmptyState, Panel } from '../ui/AdminPage';
import { Field } from '../ui/Field';
import { PluginsSkeleton } from './PluginsList';
import s from './PluginDetail.module.scss';

const { Plugins: P } = Localization.Admin;

// secretField masks values for keys that look like credentials, so secrets
// aren't shown in plain text in the admin form.
const secretField = (key: string) => /secret|password|token|apikey|api_key|\bkey\b/i.test(key);

// PluginConfigForm auto-renders an editable settings form for a plugin from its
// manifest `config` schema — no plugin-authored HTML. It loads the current
// effective values (admin overrides, else manifest defaults) and saves changes
// back through the host config endpoint, which the plugin then reads via
// owncast.config.get().
export const PluginConfigForm: FC<{ plugin: Plugin }> = ({ plugin }) => {
  const { t } = useTranslation();
  const [initialValues, setInitialValues] = useState<Record<string, any>>();
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [isDirty, setIsDirty] = useState(false);
  useUnsavedChanges(isDirty);
  const [error, setError] = useState<string | null>(null);

  const schema = plugin.config || {};
  const keys = Object.keys(schema);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    fetchData(pluginConfigUrl(plugin.slug))
      .then(values => {
        if (!cancelled) setInitialValues(values);
      })
      .catch(() => {
        if (!cancelled) setError(t(P.configLoadError));
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [plugin.slug]);

  const onFinish = async (values: Record<string, any>) => {
    setSaving(true);
    setError(null);
    try {
      await fetchData(pluginConfigUrl(plugin.slug), { method: 'POST', data: values });
      setIsDirty(false);
      message.success(t(P.configSaved));
    } catch (e: any) {
      setError(e?.message || t(P.configSaveError));
    } finally {
      setSaving(false);
    }
  };

  if (keys.length === 0) {
    return (
      <Panel>
        <EmptyState title={t(P.configEmpty)} />
      </Panel>
    );
  }
  if (loading) return <PluginsSkeleton />;

  const control = (key: string) => {
    const { type } = schema[key];
    if (type === 'boolean') return <Switch />;
    if (type === 'number') return <InputNumber style={{ width: '100%' }} />;
    return secretField(key) ? <Input.Password autoComplete="new-password" /> : <Input />;
  };

  return (
    <Panel>
      <Form
        initialValues={initialValues}
        onFinish={onFinish}
        onValuesChange={() => setIsDirty(true)}
      >
        {error && <Alert type="error" showIcon title={error} className={s.error} />}
        {keys.map(key => (
          <Field
            key={key}
            htmlFor={key}
            label={schema[key].description || key}
            compact={schema[key].type === 'boolean'}
          >
            <Form.Item
              noStyle
              name={key}
              valuePropName={schema[key].type === 'boolean' ? 'checked' : 'value'}
            >
              {control(key)}
            </Form.Item>
          </Field>
        ))}
        <div className={s.actions}>
          <Button type="primary" htmlType="submit" loading={saving}>
            {t(P.configSave)}
          </Button>
        </div>
      </Form>
    </Panel>
  );
};
