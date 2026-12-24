import { Meta, StoryObj } from '@storybook/nextjs';
import { TimeoutControl } from './TimeoutControl';

const meta = {
  title: 'DJL Stream/Chat/Timeout control',
  component: TimeoutControl,
  args: { clockSkew: 0, onChange: () => Promise.resolve() },
  parameters: {
    // It counts down.
    chromatic: { disableSnapshot: true },
  },
} satisfies Meta<typeof TimeoutControl>;

export default meta;
type Story = StoryObj<typeof meta>;

export const CanWrite: Story = {};

export const TimedOut: Story = {
  args: { timeoutUntil: new Date(Date.now() + 10 * 60 * 1000).toISOString() },
};
