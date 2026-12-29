import { ReactNode } from 'react';
import {
  Activity01Icon,
  Analytics01Icon,
  Archive02Icon,
  BubbleChatEditIcon,
  BubbleChatIcon,
  Clock04Icon,
  CopyrightIcon,
  CpuIcon,
  CursorMagicSelection01Icon,
  Film01Icon,
  Flag02Icon,
  Globe02Icon,
  GridViewIcon,
  HelpCircleIcon,
  Home01Icon,
  Key01Icon,
  Megaphone01Icon,
  Notification03Icon,
  PuzzleIcon,
  ScrollIcon,
  ServerStack01Icon,
  Settings02Icon,
  SlidersHorizontalIcon,
  Share08Icon,
  SmileIcon,
  StarIcon,
  SystemUpdate01Icon,
  UnavailableIcon,
  UserAccountIcon,
  UserLove01Icon,
  UserMultiple02Icon,
  Video01Icon,
  WebhookIcon,
} from '@hugeicons/core-free-icons';
import { Localization } from '../../../types/localization';
import { Plugin } from '../../../interfaces/plugin';
import { PluginIcon } from '../plugins/PluginIcon';
import { Icon } from '../../ui/Icon/Icon';

export type NavItem = {
  key: string;
  href: string;
  label: string;
  icon: ReactNode;
  // Things waiting for the admin on that page.
  count?: number;
  countLabel?: string;
  prominent?: boolean;
  // Extra words the command palette matches on.
  keywords?: string[];
};

export type NavGroup = { key: string; label: string; items: NavItem[] };

export type NavigationOptions = {
  // eslint-disable-next-line no-unused-vars
  t: (key: string, vars?: Record<string, string | number>) => string;
  chatDisabled: boolean;
  federationEnabled: boolean;
  pendingFeatureRequests: number;
  openReports: number;
  openNotices: number;
  plugins: Plugin[];
  upgradeVersion: string;
};

const { Nav } = Localization.Admin;
const { Operator, Safety } = Localization.Platform;

// The admin's page list. The sidebar draws it and the command palette searches
// it, so a page added here is reachable from both.
export const buildNavigation = ({
  t,
  chatDisabled,
  federationEnabled,
  pendingFeatureRequests,
  openReports,
  openNotices,
  plugins,
  upgradeVersion,
}: NavigationOptions): NavGroup[] => {
  const page = (
    href: string,
    labelKey: string,
    icon: Parameters<typeof Icon>[0]['icon'],
    extra?: Partial<NavItem>,
  ): NavItem => ({ key: href, href, label: t(labelKey), icon: <Icon icon={icon} />, ...extra });

  // Disabled plugins are left out because their admin pages do not serve. The
  // URL is a static route plus a query parameter: the admin is statically
  // exported and cannot know plugin slugs at build time.
  const pluginPages = plugins
    .filter(plugin => plugin.enabled && Object.keys(plugin.adminPages ?? {}).length > 0)
    .map(plugin => ({
      key: `/admin/plugins/configure?id=${plugin.slug}`,
      href: `/admin/plugins/configure?id=${encodeURIComponent(plugin.slug)}`,
      label: plugin.name,
      icon: <PluginIcon plugin={plugin} size="sidebar" />,
      keywords: ['plugin'],
    }));

  return [
    {
      key: 'broadcast',
      label: t(Nav.broadcast),
      items: [
        page('/admin', Nav.home, Home01Icon, { keywords: ['overview', 'dashboard'] }),
        page('/admin/viewer-info', Nav.viewers, Analytics01Icon, { keywords: ['audience'] }),
        page('/admin/stream-health', Nav.streamHealth, Activity01Icon, {
          keywords: ['performance', 'latency', 'buffering', 'errors'],
        }),
        page('/admin/recordings', Nav.recordings, Film01Icon, {
          keywords: ['record', 'video', 'download', 'archive', 'vod'],
        }),
      ],
    },
    {
      key: 'community',
      label: t(Nav.community),
      items: [
        page('/admin/users', Nav.users, UserMultiple02Icon, {
          keywords: ['moderators', 'banned', 'chat clients'],
        }),
        ...(chatDisabled
          ? []
          : [
              page('/admin/chat/messages', Nav.messages, BubbleChatIcon, {
                keywords: ['chat', 'moderation'],
              }),
              page('/admin/chat/emojis', Nav.emojis, SmileIcon, { keywords: ['chat'] }),
            ]),
        ...(federationEnabled
          ? [
              page('/admin/federation/followers', Nav.followers, UserLove01Icon, {
                keywords: ['fediverse'],
              }),
              page('/admin/config-featured', Nav.featuredStreams, StarIcon, {
                count: pendingFeatureRequests,
                countLabel: t(Nav.pendingRequests, { count: pendingFeatureRequests }),
              }),
              page('/admin/federation/actions', Nav.socialActions, Share08Icon, {
                keywords: ['fediverse', 'likes', 'shares'],
              }),
            ]
          : []),
      ],
    },
    {
      key: 'platform',
      label: t(Operator.platform),
      items: [
        page('/admin/platform/accounts', Operator.accounts, UserAccountIcon, {
          keywords: ['creators', 'suspend', 'sign up'],
        }),
        page('/admin/platform/reports', Operator.reports, Flag02Icon, {
          keywords: ['abuse', 'complaints'],
          count: openReports,
          countLabel: t(openReports === 1 ? Safety.openReports_one : Safety.openReports, {
            count: openReports,
          }),
        }),
        page('/admin/platform/copyright', Safety.Copyright.title, CopyrightIcon, {
          keywords: ['claim', 'infringement', 'dmca', 'court', 'music'],
          count: openNotices,
          countLabel: t(openNotices === 1 ? Safety.Copyright.open_one : Safety.Copyright.open, {
            count: openNotices,
          }),
        }),
        page('/admin/platform/blocked', Safety.blocked, UnavailableIcon, {
          keywords: ['ban', 'domain', 'ip address', 'network'],
        }),
        page('/admin/platform/records', Safety.records, Archive02Icon, {
          keywords: ['evidence', 'police', 'copyright', 'download'],
        }),
        page('/admin/platform/history', Safety.history, Clock04Icon, {
          keywords: ['log', 'audit', 'actions'],
        }),
        page('/admin/platform/categories', Operator.categories, GridViewIcon),
        page(
          '/admin/platform/announcements',
          Localization.Admin.Announcements.title,
          Megaphone01Icon,
          {
            keywords: ['notice', 'email', 'terms', 'breach'],
          },
        ),
        page('/admin/platform/settings', Operator.settings, SlidersHorizontalIcon, {
          keywords: ['email', 'smtp', 'sign up', 'limit'],
        }),
      ],
    },
    {
      key: 'configure',
      label: t(Nav.configure),
      items: [
        page('/admin/config/general', Nav.general, Settings02Icon, {
          keywords: ['name', 'logo', 'appearance', 'configuration', 'theme'],
        }),
        page('/admin/config/server', Nav.serverSetup, ServerStack01Icon, {
          keywords: ['stream keys', 'storage', 's3', 'password', 'port'],
        }),
        page('/admin/config-video', Nav.video, Video01Icon, {
          keywords: ['quality', 'bitrate', 'codec', 'latency'],
        }),
        page('/admin/config-chat', Nav.chat, BubbleChatEditIcon),
        page('/admin/config-federation', Nav.social, Globe02Icon, { keywords: ['fediverse'] }),
        page('/admin/config-notify', Nav.notifications, Notification03Icon, {
          keywords: ['discord', 'browser'],
        }),
      ],
    },
    {
      key: 'integrations',
      label: t(Nav.integrations),
      items: [
        page('/admin/webhooks', Nav.webhooks, WebhookIcon),
        page('/admin/access-tokens', Nav.accessTokens, Key01Icon, { keywords: ['api'] }),
        page('/admin/actions', Nav.externalActions, CursorMagicSelection01Icon, {
          keywords: ['buttons', 'links'],
        }),
        page('/admin/plugins', Nav.plugins, PuzzleIcon, { keywords: ['extensions'] }),
        ...pluginPages,
      ],
    },
    {
      key: 'system',
      label: t(Nav.system),
      items: [
        page('/admin/hardware-info', Nav.hardware, CpuIcon, {
          keywords: ['cpu', 'memory', 'disk', 'utilities'],
        }),
        page('/admin/logs', Nav.logs, ScrollIcon, { keywords: ['errors', 'warnings'] }),
        page('/admin/help', Nav.help, HelpCircleIcon, { keywords: ['documentation', 'support'] }),
        ...(upgradeVersion
          ? [
              page('/admin/upgrade', Nav.upgrade, SystemUpdate01Icon, {
                label: t(Nav.upgrade, { version: upgradeVersion }),
                prominent: true,
              }),
            ]
          : []),
      ],
    },
  ];
};

// Which item the current URL belongs to. A plugin's own page falls back to the
// Plugins entry when that plugin is not listed.
export const activeNavKey = (groups: NavGroup[], route: string, pluginId?: string): string => {
  const keys = groups.flatMap(group => group.items.map(item => item.key));
  if (route === '/admin/plugins/configure') {
    const own = `/admin/plugins/configure?id=${pluginId}`;
    return keys.includes(own) ? own : '/admin/plugins';
  }
  return keys.includes(route) ? route : '';
};
