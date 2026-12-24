import { Meta, StoryObj } from '@storybook/nextjs';
import { ChatTimeoutNotice } from './ChatTimeoutNotice';

const meta = {
  title: 'DJL Stream/Chat/Messages/Timeout notice',
  component: ChatTimeoutNotice,
  parameters: {
    // It counts down.
    chromatic: { disableSnapshot: true },
  },
} satisfies Meta<typeof ChatTimeoutNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const TimedOut: Story = { args: { endsAt: Date.now() + 10 * 60 * 1000 } };

export const AboutToEnd: Story = { args: { endsAt: Date.now() + 5 * 1000 } };
