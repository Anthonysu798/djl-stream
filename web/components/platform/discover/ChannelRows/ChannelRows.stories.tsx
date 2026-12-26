import { Meta, StoryObj } from '@storybook/nextjs';
import { ChannelRows } from './ChannelRows';

const channel = (handle: string, daysAgo?: number) => ({
  id: handle,
  handle,
  name: handle,
  title: '',
  language: 'en',
  tags: [],
  mature: false,
  isLive: false,
  viewers: 0,
  followerCount: 1200,
  lastLiveAt: daysAgo && new Date(Date.now() - daysAgo * 86_400_000).toISOString(),
});

const meta = {
  title: 'DJL Stream/Platform/Channel rows',
  component: ChannelRows,
} satisfies Meta<typeof ChannelRows>;

export default meta;

export const Offline: StoryObj<typeof meta> = {
  args: { channels: [channel('hana', 1), channel('jazzcellar', 9), channel('never_live')] },
};
