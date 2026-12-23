import { ReactNode } from 'react';
import { Button, Switch } from 'antd';
import { Delete02Icon, PuzzleIcon, RefreshIcon, Settings02Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Plugin } from '../../../interfaces/plugin';
import { formatLinkHostname } from '../../../utils/format';
import { Localization } from '../../../types/localization';
import { Icon } from '../../ui/Icon/Icon';
import { confirmAction } from '../data/confirmAction';
import { RowAction } from '../data/RowActions';
import { SafeLink } from '../data/SafeLink';
import { EmptyState, Panel } from '../ui/AdminPage';
import { PluginIcon } from './PluginIcon';
import { PermissionsToggle } from './PluginPermissions';
import { PluginStatus, PluginStatusHint } from './PluginStatus';
import cards from './PluginCards.module.scss';

export type PluginsListProps = {
  plugins: Plugin[];
  loading: boolean;
  // Slugs with a request in flight. One set per action, so work on one plugin
  // never locks the rest of the list.
  togglingNames: Set<string>;
  reloadingNames: Set<string>;
  uninstallingNames: Set<string>;
  // Slug to the newer version in the catalog, for plugins that have one.
  availableUpdates?: Map<string, string>;
  onToggleEnabled: (plugin: Plugin, enabled: boolean) => Promise<void> | void;
  onReload: (plugin: Plugin) => Promise<void> | void;
  onUninstall: (plugin: Plugin) => Promise<void> | void;
  // Installs that newer version, with the same checks as a first install.
  onUpdate?: (plugin: Plugin, version: string) => Promise<void> | void;
  onSelect: (plugin: Plugin) => void;
  // What to offer when nothing is installed yet.
  emptyAction?: ReactNode;
};

const { Plugins: P } = Localization.Admin;

export const PluginsSkeleton = () => (
  <div className={cards.list} aria-busy="true">
    <div className={cards.skeleton} />
    <div className={cards.skeleton} />
  </div>
);

// The installed plugins: what each one is, how it is doing, what it may do,
// and the switch that turns it on.
export const PluginsList = ({
  plugins,
  loading,
  togglingNames,
  reloadingNames,
  uninstallingNames,
  availableUpdates,
  onToggleEnabled,
  onReload,
  onUninstall,
  onUpdate,
  onSelect,
  emptyAction,
}: PluginsListProps) => {
  const { t } = useTranslation();

  if (plugins.length === 0) {
    if (loading) return <PluginsSkeleton />;
    return (
      <Panel>
        <EmptyState
          icon={<Icon icon={PuzzleIcon} size={20} />}
          title={t(P.emptyTitle)}
          action={emptyAction}
        >
          {t(P.emptyHint)}
        </EmptyState>
      </Panel>
    );
  }

  const confirmUpdate = (plugin: Plugin, version: string) =>
    confirmAction({
      title: t(P.updateConfirmTitle, { name: plugin.name, version }),
      content: t(P.updateConfirmDescription),
      okText: t(P.updateConfirmOk),
      cancelText: t(P.updateConfirmCancel),
      onOk: () => onUpdate(plugin, version),
    });

  const confirmUninstall = (plugin: Plugin) =>
    confirmAction({
      danger: true,
      title: t(P.uninstallConfirmTitle, { name: plugin.name }),
      content: t(P.uninstallConfirmDescription, { name: plugin.name }),
      okText: t(P.uninstallConfirmOk),
      cancelText: t(P.uninstallConfirmCancel),
      onOk: () => onUninstall(plugin),
    });

  return (
    <ul className={cards.list} aria-busy={loading || undefined}>
      {plugins.map(plugin => {
        const update = availableUpdates?.get(plugin.slug);
        const needsApproval = plugin.pendingPermissions?.length > 0;
        const isToggling = togglingNames.has(plugin.slug);

        return (
          <li key={plugin.slug} className={cards.card}>
            <PluginIcon plugin={plugin} size="list" />
            <div className={cards.body}>
              <h2 className={cards.name}>
                {plugin.name}
                <PluginStatus plugin={plugin} />
              </h2>
              <div className={cards.facts}>
                {plugin.version && <span>v{plugin.version}</span>}
                {plugin.homepage && (
                  <SafeLink href={plugin.homepage}>{formatLinkHostname(plugin.homepage)}</SafeLink>
                )}
              </div>
              {plugin.description && <p className={cards.summary}>{plugin.description}</p>}
              <PluginStatusHint plugin={plugin} className={cards.hint} />
              {plugin.lastError && (
                <div className={cards.failure}>
                  {t(P.pluginFailedToLoad)}
                  <code>{plugin.lastError}</code>
                </div>
              )}
            </div>
            <div className={cards.switch}>
              {needsApproval ? (
                <Button
                  type="primary"
                  loading={isToggling}
                  onClick={() => onToggleEnabled(plugin, true)}
                >
                  {t(P.approveButton)}
                </Button>
              ) : (
                <Switch
                  checked={plugin.enabled}
                  loading={isToggling}
                  onChange={checked => onToggleEnabled(plugin, checked)}
                  aria-label={t(P.toggleAria, { name: plugin.name })}
                />
              )}
            </div>
            <div className={cards.foot}>
              <PermissionsToggle
                permissions={plugin.permissions ?? []}
                pending={plugin.pendingPermissions}
                allowedHosts={plugin.allowedHosts}
              />
              <div className={cards.actions}>
                {update && onUpdate && (
                  <Button
                    size="small"
                    type="primary"
                    className={cards.update}
                    onClick={() => confirmUpdate(plugin, update)}
                  >
                    {t(P.browseUpdate, { version: update })}
                  </Button>
                )}
                <Button
                  size="small"
                  icon={<Icon icon={Settings02Icon} size={15} />}
                  onClick={() => onSelect(plugin)}
                >
                  {t(P.configure)}
                </Button>
                <RowAction
                  icon={RefreshIcon}
                  label={t(P.reloadTooltip)}
                  loading={reloadingNames.has(plugin.slug)}
                  disabled={!plugin.enabled}
                  onClick={() => onReload(plugin)}
                />
                <RowAction
                  danger
                  icon={Delete02Icon}
                  label={t(P.uninstallAria, { name: plugin.name })}
                  loading={uninstallingNames.has(plugin.slug)}
                  onClick={() => confirmUninstall(plugin)}
                />
              </div>
            </div>
          </li>
        );
      })}
    </ul>
  );
};
