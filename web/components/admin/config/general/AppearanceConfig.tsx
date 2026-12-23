import React, { FC, useContext, useCallback, useEffect, useMemo, useState } from 'react';
import { Alert, Button, Popconfirm, Slider, Tooltip } from 'antd';
import { useTranslation } from '../../../../utils/useTranslation';
import { EditCustomStyles } from '../../EditCustomStyles';
import { postConfigUpdateToAPI } from '../../../../utils/config-constants';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../../utils/input-statuses';
import { derivedColors } from '../../../../utils/derivedColors';
import { cssColorToHex } from '../../../../utils/cssColorToHex';
import { useDraft } from '../../../../utils/useDraft';
import { useSubmitStatus } from '../../../../utils/useSubmitStatus';
import { useUnsavedChanges } from '../../../../utils/unsavedChanges';
import { Localization } from '../../../../types/localization';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import { FormStatusIndicator } from '../../FormStatusIndicator';
import { Panel } from '../../ui/AdminPage';
import { Field } from '../../ui/Field';
import { AppearancePreview } from './AppearancePreview';
import styles from './AppearanceConfig.module.scss';

const ENDPOINT = '/appearance';
const CORNERS = 'theme-rounded-corners';

const { Appearance: Text } = Localization.Admin;

const pageColors = [
  { name: 'theme-color-background-main', label: Text.background },
  { name: 'theme-color-background-header', label: Text.header },
  { name: 'theme-color-components-content-background', label: Text.content },
  { name: 'theme-color-components-text-on-light', label: Text.textOnLight },
  { name: 'theme-color-components-text-on-dark', label: Text.textOnDark },
  { name: 'theme-color-action', label: Text.action },
  { name: 'theme-color-action-hover', label: Text.actionHover },
  { name: 'theme-color-components-primary-button-text', label: Text.buttonText },
  { name: 'theme-color-components-primary-button-border', label: Text.buttonBorder },
  { name: 'theme-color-components-chat-background', label: Text.chatBackground },
  { name: 'theme-color-components-chat-text', label: Text.chatText },
  { name: 'theme-color-components-video-status-bar-background', label: Text.statusBackground },
  { name: 'theme-color-components-video-status-bar-foreground', label: Text.statusText },
];

const chatColors = Array.from({ length: 8 }, (_, index) => ({
  name: `theme-color-users-${index}`,
  label: Text.chatColorName,
  number: index + 1,
}));

type ColorSwatchProps = {
  name: string;
  label: string;
  value: string;
  // Enabled plugins that also set this variable.
  alsoSetBy?: string[];
  onChange: (name: string, value: string) => void;
};

const ColorSwatch: FC<ColorSwatchProps> = React.memo(
  ({ name, label, value, alsoSetBy, onChange }) => {
    const { t } = useTranslation();
    const hex = cssColorToHex(value);
    return (
      <label className={styles.color} htmlFor={name}>
        <input
          type="color"
          id={name}
          value={hex}
          onChange={event => onChange(name, event.target.value)}
        />
        <span className={styles.colorText}>
          {label}
          <code>{hex}</code>
          {alsoSetBy?.length > 0 && (
            <Tooltip title={t(Text.alsoSetByPluginTooltip, { plugins: alsoSetBy.join(', ') })}>
              <small>{t(Text.alsoSetByPlugin, { plugins: alsoSetBy.join(', ') })}</small>
            </Tooltip>
          )}
        </span>
      </label>
    );
  },
);

// The light theme belongs to the admin. Viewers start from the dark one, so it
// is put aside for the moment it takes to read the defaults, with transitions
// off so that nothing on the page moves.
const readViewerDefaults = (names: string[]) => {
  const root = document.documentElement;
  const { theme } = root.dataset;
  const still = document.createElement('style');
  still.textContent = '*, *::before, *::after { transition: none !important; }';
  document.head.append(still);
  delete root.dataset.theme;
  const computed = getComputedStyle(root);
  const values = Object.fromEntries(
    names.map(name => [name, computed.getPropertyValue(`--${name}`).trim()]),
  );
  if (theme) root.dataset.theme = theme;
  // Settles the page on its own theme again before transitions return.
  computed.getPropertyValue('color');
  still.remove();
  return values;
};

// eslint-disable-next-line react/function-component-definition
export default function Appearance() {
  const { t } = useTranslation();
  const serverStatusData = useContext(ServerStatusContext);
  const { serverConfig, setFieldInConfigState } = serverStatusData;
  const { instanceDetails, styleContributors = [] } = serverConfig;
  const { appearanceVariables } = instanceDetails;

  // Map each appearance variable a plugin declares to the plugins that
  // set it, so each swatch can flag "also set by <plugin>". Plugin
  // styles render below the admin's appearance variables, so the admin's
  // value wins; the badge tells the admin a plugin is also driving that
  // color and that resetting falls back to the plugin's value.
  const pluginVarOverrides = useMemo(() => {
    const m: Record<string, string[]> = {};
    styleContributors.forEach(plugin => {
      (plugin.declaredVars || []).forEach(variable => {
        if (!m[variable]) m[variable] = [];
        m[variable].push(plugin.name);
      });
    });
    return m;
  }, [styleContributors]);

  const [defaultValues, setDefaultValues] = useState<Record<string, string>>();
  const [customValues, setCustomValues] = useDraft<Record<string, string>>(
    appearanceVariables ?? {},
  );
  const [status, setStatus] = useSubmitStatus();

  useEffect(() => {
    setDefaultValues(
      readViewerDefaults([...pageColors, ...chatColors, { name: CORNERS }].map(({ name }) => name)),
    );
  }, []);

  const updateValue = useCallback((name: string, value: string) => {
    setCustomValues(current => ({ ...current, [name]: value }));
  }, []);

  const saved = appearanceVariables ?? {};
  const hasChanged = JSON.stringify(customValues) !== JSON.stringify(saved);
  useUnsavedChanges(hasChanged);

  const save = async (value: Record<string, string>) => {
    setStatus(STATUS_PROCESSING);
    await postConfigUpdateToAPI({
      apiPath: ENDPOINT,
      data: { value },
      onSuccess: () => {
        setFieldInConfigState({
          fieldName: 'appearanceVariables',
          value,
          path: 'instanceDetails',
        });
        setStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => setStatus(STATUS_ERROR, message),
    });
  };

  const reset = () => {
    setCustomValues({});
    save({});
  };

  if (!defaultValues) {
    return null;
  }

  const values = {
    ...defaultValues,
    ...derivedColors(customValues, defaultValues),
    ...customValues,
  };
  const isBusy = status?.type === STATUS_PROCESSING;

  return (
    <>
      {styleContributors.length > 0 && (
        <Alert
          className={styles.notice}
          type="info"
          showIcon
          title={t(Text.pluginStylingActive)}
          description={t(Text.pluginStylingDescription, {
            plugins: styleContributors.map(p => p.name).join(', '),
          })}
        />
      )}
      <Panel title={t(Text.title)} description={t(Text.description)}>
        <div className={styles.layout}>
          <div>
            <h3 className={styles.groupTitle}>{t(Text.sectionColors)}</h3>
            <div className={styles.colors}>
              {pageColors.map(({ name, label }) => (
                <ColorSwatch
                  key={name}
                  name={name}
                  label={t(label)}
                  value={values[name]}
                  alsoSetBy={pluginVarOverrides[name]}
                  onChange={updateValue}
                />
              ))}
            </div>
            <h3 className={styles.groupTitle}>{t(Text.chatColors)}</h3>
            <div className={styles.colors}>
              {chatColors.map(({ name, label, number }) => (
                <ColorSwatch
                  key={name}
                  name={name}
                  label={t(label, { number })}
                  value={values[name]}
                  alsoSetBy={pluginVarOverrides[name]}
                  onChange={updateValue}
                />
              ))}
            </div>
            <Field label={t(Text.corners)} tip={t(Text.cornersTip)}>
              <Slider
                min={0}
                max={20}
                tooltip={{ formatter: value => `${value}px` }}
                onChange={value => updateValue(CORNERS, `${value}px`)}
                value={parseInt(values[CORNERS], 10) || 0}
                ariaLabelForHandle={t(Text.corners)}
              />
            </Field>
          </div>
          <div className={styles.preview}>
            <h3 className={styles.groupTitle}>{t(Text.preview)}</h3>
            <AppearancePreview name={instanceDetails.name} values={values} />
            <div className={styles.actions}>
              <Button
                type="primary"
                disabled={!hasChanged}
                loading={isBusy}
                onClick={() => save(customValues)}
              >
                {t(Text.save)}
              </Button>
              <Popconfirm
                title={t(Text.resetConfirm)}
                okText={t(Text.reset)}
                cancelText={t(Localization.Admin.Data.cancel)}
                onConfirm={reset}
              >
                <Button disabled={isBusy || Object.keys(customValues).length === 0}>
                  {t(Text.reset)}
                </Button>
              </Popconfirm>
              <FormStatusIndicator status={status} />
            </div>
          </div>
        </div>
      </Panel>
      <EditCustomStyles />
    </>
  );
}
