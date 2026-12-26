import { useEffect, useMemo, useState } from 'react';
import { Alert } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import ReactMarkdown from 'react-markdown';
import {
  DashboardSquare01Icon,
  File01Icon,
  InformationCircleIcon,
  Notification01Icon,
  Settings02Icon,
  SquareLock02Icon,
  UserIcon,
  Wrench01Icon,
} from '@hugeicons/core-free-icons';
import { Plugin, PluginCommand, PluginPermission } from '../../../interfaces/plugin';
import { Localization } from '../../../types/localization';
import { fetchText, pluginInstructionsUrl } from '../../../utils/apis';
import { Icon, IconProps } from '../../ui/Icon/Icon';
import { DataColumn, DataTable } from '../data/DataTable';
import { Pill } from '../data/Pill';
import { AdminTabs } from '../ui/AdminTabs';
import { EmptyState, PageHeader, Panel } from '../ui/AdminPage';
import { AuthGateSettingsForm } from './AuthGateSettingsForm';
import { PluginConfigForm } from './PluginConfigForm';
import { PluginIcon } from './PluginIcon';
import { PluginPermissions } from './PluginPermissions';
import { PluginStatus, PluginStatusHint } from './PluginStatus';
import s from './PluginDetail.module.scss';

const { Plugins: P } = Localization.Admin;

type CommandRow = {
  key: string;
  command: string;
  description: string;
  usage?: string;
  modOnly: boolean;
};

// Manifests name their page icons in one word. Unknown names get no icon.
const PAGE_ICONS: Record<string, IconProps['icon']> = {
  gear: Settings02Icon,
  settings: Settings02Icon,
  cog: Settings02Icon,
  wrench: Wrench01Icon,
  tool: Wrench01Icon,
  user: UserIcon,
  users: UserIcon,
  lock: SquareLock02Icon,
  security: SquareLock02Icon,
  info: InformationCircleIcon,
  about: InformationCircleIcon,
  apps: DashboardSquare01Icon,
  plugin: DashboardSquare01Icon,
  docs: File01Icon,
  page: File01Icon,
  bell: Notification01Icon,
  notifications: Notification01Icon,
};

const TabLabel = ({ icon, children }: { icon?: IconProps['icon']; children: string }) => (
  <span className={s.tab}>
    {icon && <Icon icon={icon} size={16} />}
    {children}
  </span>
);

export type PluginDetailProps = {
  plugin: Plugin;
};

// pluginAdminUrl builds the iframe URL as a same-origin absolute path.
// Globs that end in /* are stripped to the literal prefix; the plugin's
// own router serves anything beneath. A trailing "/" is appended when
// the path looks like a directory (no file extension on the last
// segment) so the host doesn't 301-redirect to canonicalize, which
// Next.js dev's trailing-slash handling can otherwise compose into a
// redirect loop. Paths whose last segment has an extension (e.g.
// "/admin/page.html") are left alone so the host actually serves the
// file instead of looking up a same-named directory.
const pluginAdminUrl = (pluginSlug: string, path: string): string => {
  let normalized = path;
  if (normalized.endsWith('/*')) {
    normalized = normalized.slice(0, -2) || '/';
  } else if (normalized.endsWith('*')) {
    normalized = normalized.slice(0, -1);
  }
  if (!normalized.startsWith('/')) {
    normalized = `/${normalized}`;
  }
  const lastSegment = normalized.split('/').filter(Boolean).pop() ?? '';
  const looksLikeFile = lastSegment.includes('.');
  if (!looksLikeFile && !normalized.endsWith('/')) {
    normalized = `${normalized}/`;
  }
  return `/plugins/${encodeURIComponent(pluginSlug)}${normalized}`;
};

// PluginInstructions fetches the plugin's bundled INSTRUCTIONS.md and
// renders it as markdown. The endpoint serves raw markdown (admin-gated),
// so we read it as text and hand it to ReactMarkdown. Fetched on mount and
// whenever the slug changes (navigating between plugins).
const PluginInstructions = ({ slug }: { slug: string }) => {
  const { t } = useTranslation();
  const [markdown, setMarkdown] = useState<string | null>(null);
  const [error, setError] = useState(false);

  useEffect(() => {
    let cancelled = false;
    setMarkdown(null);
    setError(false);
    fetchText(pluginInstructionsUrl(slug))
      .then(text => {
        if (!cancelled) setMarkdown(text);
      })
      .catch(() => {
        if (!cancelled) setError(true);
      });
    return () => {
      cancelled = true;
    };
  }, [slug]);

  if (error) return <Alert type="error" showIcon title={t(P.instructionsLoadError)} />;
  return (
    <Panel>
      <div className={s.instructions} aria-busy={markdown === null || undefined}>
        <ReactMarkdown>{markdown ?? ''}</ReactMarkdown>
      </div>
    </Panel>
  );
};

// PluginDetail renders the per-plugin view: metadata header + a tab for
// each admin page declared in the plugin's manifest. Each tab body is an
// iframe pointing at the plugin's own HTTP namespace.
//
// Declared pages are de-duplicated by the iframe URL they resolve to —
// manifests commonly list both `/admin` and `/admin/*` so the host's
// auth gating covers the page and anything beneath it, but for the user
// those are one logical page, not two tabs.
export const PluginDetail = ({ plugin }: PluginDetailProps) => {
  const { t } = useTranslation();
  const uniquePages = useMemo(() => {
    const seen = new Set<string>();
    return Object.entries(plugin.adminPages ?? {})
      .map(([path, page]) => ({ ...page, url: pluginAdminUrl(plugin.slug, path) }))
      .filter(page => {
        if (seen.has(page.url)) return false;
        seen.add(page.url);
        return true;
      });
  }, [plugin.adminPages, plugin.slug]);

  const permissionsTab = useMemo(() => {
    const permissions = plugin.permissions ?? [];
    return {
      key: '__permissions',
      label: <TabLabel>{t(P.permissionsTab)}</TabLabel>,
      children: (
        <Panel>
          {permissions.length === 0 ? (
            <EmptyState
              icon={<Icon icon={SquareLock02Icon} size={20} />}
              title={t(P.noPermissionsTitle)}
            >
              {t(P.noPermissionsDescription)}
            </EmptyState>
          ) : (
            <PluginPermissions
              permissions={permissions}
              pending={plugin.pendingPermissions}
              allowedHosts={plugin.allowedHosts}
            />
          )}
        </Panel>
      ),
    };
  }, [plugin.permissions, plugin.pendingPermissions, plugin.allowedHosts, t]);

  // Chat commands the plugin registered (reported via register(), so only
  // present once the plugin is loaded). Shown as its own tab when non-empty.
  const commandRows = useMemo(
    () =>
      (plugin.commands ?? []).map((cmd: PluginCommand): CommandRow => ({
        key: `${cmd.prefix ?? '!'}${cmd.name}`,
        command: `${cmd.prefix ?? '!'}${cmd.name}`,
        description: cmd.description ?? '',
        usage: cmd.usage,
        modOnly: !!cmd.modOnly,
      })),
    [plugin.commands],
  );

  const commandsTab = useMemo(() => {
    if (commandRows.length === 0) return null;
    const columns: DataColumn<CommandRow>[] = [
      {
        title: t(P.commandColumnHeader),
        dataIndex: 'command',
        key: 'command',
        width: '16rem',
        narrow: 'lead',
        render: (command, row) => (
          <span className={s.command}>
            <code>{command}</code>
            {row.modOnly && <Pill>{t(P.modOnlyTag)}</Pill>}
          </span>
        ),
      },
      {
        title: t(P.descriptionColumnHeader),
        dataIndex: 'description',
        key: 'description',
        narrow: 'block',
        render: (description, row) => (
          <>
            {description}
            {row.usage && <code className={s.usage}>{row.usage}</code>}
          </>
        ),
      },
    ];
    return {
      key: '__commands',
      label: <TabLabel>{t(P.commandsTab)}</TabLabel>,
      children: (
        <Panel flush>
          <DataTable columns={columns} dataSource={commandRows} rowKey="key" />
        </Panel>
      ),
    };
  }, [commandRows, t]);

  const pageTabs = useMemo(
    () =>
      uniquePages.map(page => {
        const icon = PAGE_ICONS[page.icon?.toLowerCase()];
        return {
          key: page.url,
          label: <TabLabel icon={icon}>{page.title}</TabLabel>,
          children: (
            <iframe
              title={`${plugin.name}: ${page.title}`}
              src={page.url}
              // allow-downloads: plugin admin pages can trigger file
              // downloads (e.g. exporting data the plugin stored).
              // allow-modals: lets them use confirm()/alert()/prompt()
              // for destructive-action confirmations. Both are normal
              // capabilities of an admin page; the page is same-origin and
              // admin-gated, so neither widens the trust boundary that
              // allow-same-origin + allow-scripts already grants.
              sandbox="allow-same-origin allow-scripts allow-forms allow-popups allow-downloads allow-modals"
              className={s.iframe}
            />
          ),
        };
      }),
    [uniquePages, plugin.name],
  );

  const instructionsTab = useMemo(
    () =>
      plugin.hasInstructions
        ? {
            key: '__instructions',
            label: <TabLabel icon={File01Icon}>{t(P.instructionsTab)}</TabLabel>,
            children: <PluginInstructions slug={plugin.slug} />,
          }
        : null,
    [plugin.hasInstructions, plugin.slug, t],
  );

  // Auto-generated settings form, rendered from the plugin's manifest `config`
  // schema. Only shown when the plugin declares config fields — no plugin HTML
  // required.
  const configTab = useMemo(
    () =>
      plugin.config && Object.keys(plugin.config).length > 0
        ? {
            key: '__config',
            label: <TabLabel icon={Settings02Icon}>{t(P.configTab)}</TabLabel>,
            children: <PluginConfigForm plugin={plugin} />,
          }
        : null,
    [plugin, t],
  );
  const authGateSettingsTab = useMemo(
    () =>
      plugin.permissions?.includes(PluginPermission.AuthGate)
        ? {
            key: '__auth-settings',
            label: <TabLabel icon={SquareLock02Icon}>{t(P.authSettingsTab)}</TabLabel>,
            children: <AuthGateSettingsForm plugin={plugin} />,
          }
        : null,
    [plugin, t],
  );

  const tabs = useMemo(() => {
    const base = [
      ...pageTabs,
      permissionsTab,
      ...(authGateSettingsTab ? [authGateSettingsTab] : []),
      ...(configTab ? [configTab] : []),
      ...(commandsTab ? [commandsTab] : []),
    ];
    // Instructions sits as the second tab: after the first admin page (or
    // after Permissions when the plugin declares no admin pages), so the
    // primary page stays the landing tab.
    return instructionsTab ? [base[0], instructionsTab, ...base.slice(1)] : base;
  }, [instructionsTab, pageTabs, permissionsTab, authGateSettingsTab, configTab, commandsTab]);

  return (
    <>
      <PageHeader
        title={
          <span className={s.title}>
            <PluginIcon plugin={plugin} size="list" />
            {plugin.name}
            <PluginStatus plugin={plugin} />
          </span>
        }
        description={
          <>
            {plugin.description}
            {plugin.version && <span className={s.version}>v{plugin.version}</span>}
          </>
        }
      />

      <PluginStatusHint plugin={plugin} className={s.hint} />
      {plugin.lastError && (
        <Alert
          type="error"
          showIcon
          className={s.error}
          title={t(P.pluginErrorTitle)}
          description={plugin.lastError}
        />
      )}

      {/* The key starts another plugin on its own first tab. */}
      <AdminTabs key={plugin.slug} defaultActiveKey={tabs[0]?.key} items={tabs} />
    </>
  );
};
