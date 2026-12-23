import { useMemo, useState } from 'react';
import cn from 'classnames';
import { Button, Select } from 'antd';
import { PackageIcon, WifiDisconnected01Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/useTranslation';
import { Localization } from '../../../types/localization';
import { isPluginUpdateAvailable } from '../../../utils/apis';
import { formatLinkHostname } from '../../../utils/format';
import { readableBytes } from '../../../utils/images';
import { Icon } from '../../ui/Icon/Icon';
import { Pill } from '../data/Pill';
import { SafeLink } from '../data/SafeLink';
import { SearchField } from '../data/Toolbar';
import { EmptyState, Panel } from '../ui/AdminPage';
import { RegistryPluginIcon } from './PluginIcon';
import { PermissionsToggle } from './PluginPermissions';
import { PluginsSkeleton } from './PluginsList';
import { permissionNameKey } from './permissionDescriptions';
import cards from './PluginCards.module.scss';

// RegistryManifest is the embedded plugin.manifest.json from inside the
// .ocpkg, surfaced by the registry so the Browse tab can preview what
// a plugin asks for before the admin clicks Install. Only the fields
// the UI actually renders are typed here; the registry can send extra
// fields without breaking the page.
export type RegistryManifest = {
  permissions?: string[];
  // Canonical category slug (e.g. "chat-bots"); see categoryNameKey.
  category?: string;
};

// One published plugin in the registry's browse payload. Mirrors the
// publishedPluginView shape from the directory's plugin_browse.go;
// keep these aligned. `slug` is the canonical identifier (URL segment,
// install request body); `name` is the human-readable display name.
export type RegistryPlugin = {
  slug: string;
  name: string;
  summary?: string;
  homepage?: string;
  tags?: string[];
  iconURL?: string;
  // Author-supplied screenshot/preview image for the listing. Wider
  // than the square icon; rendered below the summary when present.
  previewURL?: string;
  authorName?: string;
  // Optional public link for the author (personal site, GitHub
  // profile). When present the "by ..." line links to it.
  authorURL?: string;
  // Canonical category slug from the taxonomy below. The registry
  // mirrors it top-level from the manifest; older registries only
  // embed it inside latest.manifest, so read via pluginCategory().
  category?: string;
  latest?: {
    version: string;
    sizeBytes?: number;
    sha256?: string;
    // Embedded manifest for the latest version. The registry inlines
    // it so Browse cards can show permissions (and other manifest
    // metadata) without a second round-trip per card.
    manifest?: RegistryManifest;
  };
  versions?: { version: string }[];
};

const { Plugins: P } = Localization.Admin;

// Canonical plugin category taxonomy (slug -> label i18n key). Keep in
// lock-step with the registry's category list and
// Localization.Admin.Plugins.Categories.
const categoryNameKey: Record<string, string> = {
  'chat-bots': Localization.Admin.Plugins.Categories.chatBots,
  'chat-filters': Localization.Admin.Plugins.Categories.chatFilters,
  moderation: Localization.Admin.Plugins.Categories.moderation,
  authentication: Localization.Admin.Plugins.Categories.authentication,
  themes: Localization.Admin.Plugins.Categories.themes,
  overlays: Localization.Admin.Plugins.Categories.overlays,
  notifications: Localization.Admin.Plugins.Categories.notifications,
  integrations: Localization.Admin.Plugins.Categories.integrations,
  video: Localization.Admin.Plugins.Categories.video,
  analytics: Localization.Admin.Plugins.Categories.analytics,
  games: Localization.Admin.Plugins.Categories.games,
  'viewer-ui': Localization.Admin.Plugins.Categories.viewerUi,
  'admin-utilities': Localization.Admin.Plugins.Categories.adminUtilities,
  examples: Localization.Admin.Plugins.Categories.examples,
  other: Localization.Admin.Plugins.Categories.other,
};

// A plugin's category, preferring the registry's top-level mirror and
// falling back to the embedded manifest so catalogs from a registry
// that predates the top-level field still filter.
const pluginCategory = (p: RegistryPlugin) => p.category ?? p.latest?.manifest?.category;

export type BrowseRegistryProps = {
  // Map of installed plugin slug -> currently-installed version, so
  // each card can decide whether to render Install / Installed /
  // Update.
  installedVersions: Map<string, string>;
  // The registry's published plugins. Fetched by the parent so the
  // same data backs the Browse tab and the Installed tab's
  // "update available" tags.
  registry: RegistryPlugin[];
  registryLoading: boolean;
  // Non-null when the registry fetch failed (network error, host
  // returned a non-2xx, etc.). Renders the "catalog unavailable"
  // state with a retry button. `null` means the fetch succeeded
  // (the array may still be empty: that's the "no plugins published
  // yet" state, distinct from "catalog is offline").
  registryError?: string | null;
  // Called when the admin clicks Install or Update. The parent runs
  // the registry-install endpoint, refreshes both lists, and (for
  // non-enabled plugins) opens the InstallConfirmModal.
  onInstall: (slug: string, version: string) => Promise<void>;
  // Called when the admin clicks Retry after a catalog fetch
  // failure. Should re-attempt the registry list fetch.
  onRetry?: () => void;
};

// BrowseRegistry renders the publicly-available plugins as a list of
// cards inside the Browse tab. The bytes never pass through the
// browser: the server downloads from the registry, verifies
// SHA256, and runs the same Install path as a manual .ocpkg upload.
export const BrowseRegistry = ({
  installedVersions,
  registry,
  registryLoading,
  registryError = null,
  onInstall,
  onRetry,
}: BrowseRegistryProps) => {
  const { t } = useTranslation();
  // Names whose install POST is in flight; per-card spinner state so
  // multiple installs don't lock the whole list.
  const [installing, setInstalling] = useState<Set<string>>(new Set());
  // Client-side filters over the loaded registry payload. Options are
  // derived from what's actually present so the controls never offer a
  // choice that matches nothing.
  const [permissionFilter, setPermissionFilter] = useState<string[]>([]);
  const [authorFilter, setAuthorFilter] = useState<string>();
  const [categoryFilter, setCategoryFilter] = useState<string>();
  // Free-text search over plugin names and summaries.
  const [searchTerm, setSearchTerm] = useState('');

  // Unknown slug falls back to the raw value so a newer registry
  // doesn't render blank labels.
  const categoryLabel = (slug: string) => (categoryNameKey[slug] ? t(categoryNameKey[slug]) : slug);

  const permissionOptions = useMemo(() => {
    const perms = new Set<string>();
    registry.forEach(p => p.latest?.manifest?.permissions?.forEach(perm => perms.add(perm)));
    return [...perms]
      .map(perm => ({
        value: perm,
        label: permissionNameKey[perm] ? t(permissionNameKey[perm]) : perm,
      }))
      .sort((a, b) => a.label.localeCompare(b.label));
  }, [registry, t]);

  const authorOptions = useMemo(() => {
    const authors = new Set<string>();
    registry.forEach(p => p.authorName && authors.add(p.authorName));
    return [...authors].sort().map(name => ({ value: name, label: name }));
  }, [registry]);

  // Empty until the registry starts publishing categories; the whole
  // category Select is hidden in that case.
  const categoryOptions = useMemo(() => {
    const categories = new Set<string>();
    registry.forEach(p => {
      const category = pluginCategory(p);
      if (category) categories.add(category);
    });
    return [...categories]
      .map(slug => ({
        value: slug,
        label: categoryNameKey[slug] ? t(categoryNameKey[slug]) : slug,
      }))
      .sort((a, b) => a.label.localeCompare(b.label));
  }, [registry, t]);

  const filteredRegistry = useMemo(
    () =>
      registry.filter(p => {
        const search = searchTerm.trim().toLowerCase();
        if (
          search &&
          !p.name.toLowerCase().includes(search) &&
          !(p.summary ?? '').toLowerCase().includes(search)
        ) {
          return false;
        }
        if (authorFilter && p.authorName !== authorFilter) return false;
        if (categoryFilter && pluginCategory(p) !== categoryFilter) return false;
        const perms = p.latest?.manifest?.permissions ?? [];
        // A plugin matches when it declares ALL selected permissions.
        return permissionFilter.every(perm => perms.includes(perm));
      }),
    [registry, permissionFilter, authorFilter, categoryFilter, searchTerm],
  );

  const clearFilters = () => {
    setPermissionFilter([]);
    setAuthorFilter(undefined);
    setCategoryFilter(undefined);
    setSearchTerm('');
  };

  const triggerInstall = async (plugin: RegistryPlugin) => {
    if (!plugin.latest) return;
    const { slug } = plugin;
    setInstalling(prev => new Set(prev).add(slug));
    try {
      await onInstall(slug, plugin.latest.version);
    } finally {
      setInstalling(prev => {
        const next = new Set(prev);
        next.delete(slug);
        return next;
      });
    }
  };

  if (registryLoading) return <PluginsSkeleton />;

  // The reason is shown as it came, for whoever has to fix the connection.
  if (registryError !== null) {
    return (
      <Panel>
        <EmptyState
          icon={<Icon icon={WifiDisconnected01Icon} size={20} />}
          title={t(P.browseUnavailableTitle)}
          action={onRetry && <Button onClick={onRetry}>{t(P.browseUnavailableRetry)}</Button>}
        >
          {t(P.browseUnavailableDescription)}
          <div className={cards.message}>{registryError}</div>
        </EmptyState>
      </Panel>
    );
  }

  if (registry.length === 0) {
    return (
      <Panel>
        <EmptyState icon={<Icon icon={PackageIcon} size={20} />} title={t(P.browseEmpty)}>
          {t(P.browseEmptyHint)}
        </EmptyState>
      </Panel>
    );
  }

  const installButton = (plugin: RegistryPlugin) => {
    const installed = installedVersions.get(plugin.slug);
    const latest = plugin.latest?.version;
    const hasUpdate = installed !== undefined && isPluginUpdateAvailable(installed, latest);

    if (installed !== undefined && !hasUpdate) {
      return <Pill tone="ok">{t(P.browseInstalled)}</Pill>;
    }
    return (
      <Button
        size="small"
        type="primary"
        disabled={!plugin.latest}
        loading={installing.has(plugin.slug)}
        onClick={() => triggerInstall(plugin)}
      >
        {hasUpdate ? t(P.browseUpdate, { version: latest }) : t(P.browseInstall)}
      </Button>
    );
  };

  const authorOf = (plugin: RegistryPlugin) => {
    if (!plugin.authorName) return null;
    const by = t(P.browseAuthor, { name: plugin.authorName });
    return plugin.authorURL ? <SafeLink href={plugin.authorURL}>{by}</SafeLink> : <span>{by}</span>;
  };

  return (
    <>
      <div className={cards.filters}>
        <SearchField value={searchTerm} onChange={setSearchTerm} label={t(P.browseSearch)} />
        {categoryOptions.length > 0 && (
          <Select
            allowClear
            aria-label={t(P.browseFilterCategory)}
            placeholder={t(P.browseFilterCategory)}
            value={categoryFilter}
            onChange={setCategoryFilter}
            options={categoryOptions}
          />
        )}
        <Select
          mode="multiple"
          allowClear
          maxTagCount="responsive"
          aria-label={t(P.browseFilterPermissions)}
          placeholder={t(P.browseFilterPermissions)}
          value={permissionFilter}
          onChange={setPermissionFilter}
          options={permissionOptions}
        />
        <Select
          allowClear
          aria-label={t(P.browseFilterAuthor)}
          placeholder={t(P.browseFilterAuthor)}
          value={authorFilter}
          onChange={setAuthorFilter}
          options={authorOptions}
        />
      </div>

      {filteredRegistry.length === 0 ? (
        <Panel>
          <EmptyState
            title={t(P.browseFilteredEmpty)}
            action={<Button onClick={clearFilters}>{t(P.browseClearFilters)}</Button>}
          />
        </Panel>
      ) : (
        <ul className={cn(cards.list, cards.grid)}>
          {filteredRegistry.map(plugin => {
            const category = pluginCategory(plugin);
            return (
              <li key={plugin.slug} className={cards.card}>
                <RegistryPluginIcon url={plugin.iconURL} />
                <div className={cards.body}>
                  <h2 className={cards.name}>
                    <span>{plugin.name}</span>
                    {category && <Pill>{categoryLabel(category)}</Pill>}
                  </h2>
                  <div className={cards.facts}>
                    {authorOf(plugin)}
                    {plugin.latest && <span>v{plugin.latest.version}</span>}
                    {plugin.latest?.sizeBytes > 0 && (
                      <span>{readableBytes(plugin.latest.sizeBytes)}</span>
                    )}
                    {plugin.homepage && (
                      <SafeLink href={plugin.homepage}>
                        {formatLinkHostname(plugin.homepage)}
                      </SafeLink>
                    )}
                  </div>
                  {plugin.summary && <p className={cards.summary}>{plugin.summary}</p>}
                  {plugin.previewURL && (
                    <img
                      className={cards.preview}
                      src={plugin.previewURL}
                      alt={t(P.browsePreviewAlt, { name: plugin.name })}
                      loading="lazy"
                    />
                  )}
                  {plugin.tags?.length > 0 && (
                    <div className={cards.tags}>
                      {plugin.tags.map(tag => (
                        <Pill key={tag}>{tag}</Pill>
                      ))}
                    </div>
                  )}
                </div>
                <div className={cards.foot}>
                  <PermissionsToggle permissions={plugin.latest?.manifest?.permissions ?? []} />
                  <div className={cards.actions}>{installButton(plugin)}</div>
                </div>
              </li>
            );
          })}
        </ul>
      )}
    </>
  );
};
