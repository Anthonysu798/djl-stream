import { Meta, StoryObj } from '@storybook/nextjs';
import { Button } from 'antd';
import { Popover } from './Popover';

const meta = {
  title: 'DJL Stream/Primitives/Popover',
  component: Popover,
  decorators: [
    Story => (
      <div style={{ padding: '2rem 2rem 8rem 12rem' }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof Popover>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Open: Story = {
  args: {
    open: true,
    title: 'Never miss a set',
    content: 'Get a notification when the stream starts.',
    children: <Button>Notify</Button>,
  },
};
