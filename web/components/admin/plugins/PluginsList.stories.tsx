import { Meta, StoryObj } from '@storybook/nextjs';
import { Plugin, PluginPermission } from '../../../interfaces/plugin';
import { PluginDetail } from './PluginDetail';
import { PluginsList } from './PluginsList';

const plugin = (values: Partial<Plugin>): Plugin => ({
  slug: 'welcome-bot',
  name: 'Welcome Bot',
  version: '1.1.0',
  description: 'Greets new chat participants with a message you write.',
  path: '/plugins/welcome-bot',
  enabled: true,
  loaded: true,
  discoveredAt: '2026-01-01T00:00:00Z',
  permissions: [PluginPermission.ChatSend, PluginPermission.NetworkFetch],
  allowedHosts: ['api.example.com'],
  ...values,
});

const plugins = [
  plugin({}),
  plugin({
    slug: 'now-playing',
    name: 'Now Playing',
    loaded: false,
    pendingPermissions: [PluginPermission.NetworkFetch],
  }),
  plugin({ slug: 'raids', name: 'Raid Alerts', loaded: false, lastError: 'missing plugin.wasm' }),
  plugin({ slug: 'quiet', name: 'Quiet Hours', autoDisabled: true }),
  plugin({ slug: 'stats', name: 'Stream Stats', enabled: false, loaded: false, permissions: [] }),
];

const meta = {
  title: 'DJL Stream/Admin/Plugins/PluginsList',
  component: PluginsList,
  args: {
    plugins,
    loading: false,
    togglingNames: new Set<string>(),
    reloadingNames: new Set<string>(),
    uninstallingNames: new Set<string>(),
    availableUpdates: new Map([['welcome-bot', '1.2.0']]),
    onToggleEnabled: () => {},
    onReload: () => {},
    onUninstall: () => {},
    onUpdate: () => {},
    onSelect: () => {},
  },
} satisfies Meta<typeof PluginsList>;

export default meta;
type Story = StoryObj<typeof meta>;

export const EveryState: Story = {};
export const Loading: Story = { args: { plugins: [], loading: true } };
export const Empty: Story = { args: { plugins: [] } };

export const Detail: Story = {
  render: () => (
    <PluginDetail
      plugin={plugin({ commands: [{ name: 'hello', description: 'Says hello', modOnly: true }] })}
    />
  ),
};
