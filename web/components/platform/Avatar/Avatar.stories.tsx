import { Meta, StoryObj } from '@storybook/nextjs';
import { Avatar } from './Avatar';

const meta = {
  title: 'DJL Stream/Platform/Avatar',
  component: Avatar,
  args: { name: 'nightowl_dj', size: 48 },
} satisfies Meta<typeof Avatar>;

export default meta;
type Story = StoryObj<typeof meta>;

export const WithoutPicture: Story = {};

export const Live: Story = { args: { live: true } };

export const Colors: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 8 }}>
      {['anna', 'bea', 'cleo', 'dana', 'elif', 'finn', 'gita', 'hana'].map(name => (
        <Avatar key={name} name={name} size={40} />
      ))}
    </div>
  ),
};
