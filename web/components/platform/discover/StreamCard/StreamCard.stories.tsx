import { Meta, StoryObj } from '@storybook/nextjs';
import { StreamCard } from './StreamCard';

const live = {
  id: '1',
  handle: 'nightowl_dj',
  name: 'nightowl_dj',
  title: 'Four hours of deep house from the rooftop, requests open',
  category: { slug: 'dj-sets', name: 'DJ Sets', channels: 3, viewers: 4200 },
  language: 'en',
  tags: ['house', 'vinyl', 'requests'],
  mature: false,
  isLive: true,
  viewers: 1840,
  startedAt: new Date(Date.now() - 95 * 60_000).toISOString(),
  thumbnailUrl: '/img/favicon/android-icon-512x512.png',
  followerCount: 24100,
};

const meta = {
  title: 'DJL Stream/Platform/Stream card',
  component: StreamCard,
  decorators: [
    Story => (
      <div style={{ width: 300 }}>
        <Story />
      </div>
    ),
  ],
  args: { channel: live },
} satisfies Meta<typeof StreamCard>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Live: Story = {};

export const WithoutThumbnail: Story = { args: { channel: { ...live, thumbnailUrl: undefined } } };

export const Mature: Story = { args: { channel: { ...live, mature: true } } };

export const Offline: Story = {
  args: {
    channel: {
      ...live,
      isLive: false,
      viewers: 0,
      startedAt: undefined,
      thumbnailUrl: undefined,
      lastLiveAt: new Date(Date.now() - 3 * 86_400_000).toISOString(),
    },
  },
};
