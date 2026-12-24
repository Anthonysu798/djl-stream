import { Meta, StoryObj } from '@storybook/nextjs';
import { TimeoutControl } from './TimeoutControl';

const meta = {
  title: 'DJL Stream/Chat/Timeout control',
  component: TimeoutControl,
  args: { onChange: () => Promise.resolve() },
  parameters: {
    // It counts down.
    chromatic: { disableSnapshot: true },
  },
} satisfies Meta<typeof TimeoutControl>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CanWrite: Story = { args: { endsAt: null } };

export const TimedOut: Story = { args: { endsAt: Date.now() + 10 * 60 * 1000 } };
