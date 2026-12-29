import { Meta, StoryObj } from '@storybook/nextjs';
import { useState } from 'react';
import { Button } from 'antd';
import { useTranslation } from '../../../utils/i18n';
import { AdminFixture } from './AdminFixture';
import { CommandMenu } from './CommandMenu';
import { Sidebar } from './Sidebar';
import { ThemeToggle } from './ThemeToggle';
import { TopBar } from './TopBar';
import { buildNavigation } from './navigation';

const meta = {
  title: 'DJL Stream/Admin/Shell',
  parameters: { layout: 'fullscreen' },
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const noop = () => {};

const Navigation = ({ rail = false }: { rail?: boolean }) => {
  const { t } = useTranslation();
  const [active, setActive] = useState('/admin');
  const groups = buildNavigation({
    t,
    federationEnabled: true,
    chatDisabled: false,
    pendingFeatureRequests: 3,
    openReports: 2,
    openNotices: 1,
    plugins: [],
    upgradeVersion: '0.5.0',
  });
  return (
    // Stops the links leaving the story and moves the marker instead.
    // eslint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-static-element-interactions
    <div
      style={{ width: rail ? 64 : 248, height: 860 }}
      onClickCapture={event => {
        const href = (event.target as HTMLElement).closest('a')?.getAttribute('href');
        if (!href) return;
        event.preventDefault();
        event.stopPropagation();
        setActive(href);
      }}
    >
      <Sidebar groups={groups} activeKey={active} rail={rail} />
    </div>
  );
};

export const SidebarOpen: Story = { render: () => <Navigation /> };
export const SidebarRail: Story = { render: () => <Navigation rail /> };

const bar = { rail: false, menuOpen: false, onToggleRail: noop, onOpenMenu: noop };

export const TopBarLive: Story = {
  render: () => (
    <AdminFixture online>
      <TopBar {...bar} onOpenSearch={noop} onCompose={noop} />
    </AdminFixture>
  ),
};

export const TopBarReconnecting: Story = {
  render: () => (
    <AdminFixture online reconnecting>
      <TopBar {...bar} onOpenSearch={noop} />
    </AdminFixture>
  ),
};

export const TopBarOffline: Story = {
  render: () => (
    <AdminFixture>
      <TopBar {...bar} onOpenSearch={noop} />
    </AdminFixture>
  ),
};

const Search = () => {
  const [open, setOpen] = useState(true);
  return (
    <>
      <Button onClick={() => setOpen(true)}>Open search</Button>
      <CommandMenu
        open={open}
        onClose={() => setOpen(false)}
        commands={['Home', 'Viewers', 'Stream health', 'Copy the server URL'].map(label => ({
          id: label,
          label,
          run: noop,
        }))}
      />
    </>
  );
};

export const CommandSearch: Story = { render: () => <Search /> };

export const Theme: Story = { render: () => <ThemeToggle /> };
