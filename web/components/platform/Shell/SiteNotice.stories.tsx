import { Meta, StoryObj } from '@storybook/nextjs';
import { SiteNotice } from './SiteNotice';

const meta = {
  title: 'DJL Stream/Platform/Site notice',
  component: SiteNotice,
  parameters: { layout: 'fullscreen' },
} satisfies Meta<typeof SiteNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithLink: Story = {
  args: {
    notice: { id: 'terms', text: 'Our terms change on 1 March.', linkUrl: '/legal/terms/' },
  },
};

export const Long: Story = {
  args: {
    notice: {
      id: 'maintenance',
      text: 'The site is closed for maintenance on Sunday from 6 to 8 in the morning. Streams that are live then end, and the chats of all channels are empty afterwards.',
    },
  },
};
