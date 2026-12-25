import { Meta, StoryObj } from '@storybook/nextjs';
import { LevelProgress } from './LevelProgress';

const level = {
  level: 7,
  xp: 2360,
  levelStartXp: 2100,
  nextLevelXp: 2800,
  streakDays: 4,
  canClaim: true,
  nextReward: 100,
};

const meta = {
  title: 'DJL Stream/Platform/Level progress',
  component: LevelProgress,
  args: { level },
} satisfies Meta<typeof LevelProgress>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Small: Story = {};

export const Large: Story = { args: { large: true } };

export const Highest: Story = {
  args: { level: { ...level, level: 100, xp: 512000, levelStartXp: 495000, nextLevelXp: 495000 } },
};
