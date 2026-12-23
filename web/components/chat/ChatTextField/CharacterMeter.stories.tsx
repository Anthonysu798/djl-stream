import { Meta, StoryObj } from '@storybook/nextjs';
import { CharacterMeter } from './CharacterMeter';

const meta = {
  title: 'DJL Stream/Chat/Character meter',
  component: CharacterMeter,
  args: { limit: 300 },
} satisfies Meta<typeof CharacterMeter>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Filling: Story = { args: { count: 250 } };
export const NearTheLimit: Story = { args: { count: 288 } };
export const OverTheLimit: Story = { args: { count: 314 } };
