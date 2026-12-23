import { Meta, StoryObj } from '@storybook/nextjs';
import { LiveBadge } from './LiveBadge';

const meta = {
  title: 'DJL Stream/Primitives/Live badge',
  component: LiveBadge,
} satisfies Meta<typeof LiveBadge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OnAir: Story = { args: { online: true } };
export const Offline: Story = { args: { online: false } };
