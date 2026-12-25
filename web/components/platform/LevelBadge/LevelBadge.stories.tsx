import { Meta, StoryObj } from '@storybook/nextjs';
import { BADGE_STEPS, LevelBadge } from './LevelBadge';

const meta = {
  title: 'DJL Stream/Platform/Level badge',
  component: LevelBadge,
  args: { level: 7 },
} satisfies Meta<typeof LevelBadge>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Small: Story = {};

export const Large: Story = { args: { level: 64, large: true } };

export const EveryStep: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 8 }}>
      {[...BADGE_STEPS, 100].map(level => (
        <LevelBadge key={level} level={level} />
      ))}
    </div>
  ),
};
