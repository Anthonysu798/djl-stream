import { Meta, StoryObj } from '@storybook/nextjs';
import { ToastStackProvider } from '../../arc/toast-stack/toast-stack';
import { AboutPanel } from './AboutPanel';
import { ChannelIdentity } from './ChannelIdentity';
import { examplePage } from './channelPage.fixture';
import { OfflineStage } from './OfflineStage';
import { PastStreams } from './PastStreams';

const meta = {
  title: 'DJL Stream/Platform/Channel/Page parts',
  component: ChannelIdentity,
  args: {
    page: examplePage,
    follow: { isFollowing: false, busy: false, toggle: async () => undefined },
  },
  decorators: [
    Story => (
      <ToastStackProvider>
        <Story />
      </ToastStackProvider>
    ),
  ],
} satisfies Meta<typeof ChannelIdentity>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Live: Story = {};

export const Phone: Story = {
  args: { compact: true },
  decorators: [
    Story => (
      <div style={{ width: 390 }}>
        <Story />
      </div>
    ),
  ],
};

export const Own: Story = {
  args: { page: { ...examplePage, viewer: { ...examplePage.viewer, isOwner: true } } },
};

export const Offline: Story = {
  render: () => (
    <OfflineStage
      page={{
        ...examplePage,
        channel: { ...examplePage.channel, isLive: false, lastLiveAt: '2026-01-20T12:00:00Z' },
      }}
    />
  ),
};

export const About: Story = { render: () => <AboutPanel page={examplePage} /> };

export const Past: Story = {
  render: () => <PastStreams name="nightowl" broadcasts={examplePage.broadcasts} />,
};
