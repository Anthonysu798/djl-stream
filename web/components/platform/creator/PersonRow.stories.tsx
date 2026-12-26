import { Meta, StoryObj } from '@storybook/nextjs';
import { Button } from '../Button/Button';
import { PersonRow } from './PersonRow';

const meta = {
  title: 'DJL Stream/Platform/Creator/Person row',
  component: PersonRow,
  decorators: [
    Story => (
      <ul style={{ margin: 0, padding: 0 }}>
        <Story />
      </ul>
    ),
  ],
  args: { person: { username: 'vinylbea', level: 36, since: '2026-12-01T12:00:00Z' } },
} satisfies Meta<typeof PersonRow>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Follower: Story = { args: { time: 'Since Dec 1, 2026' } };

export const Banned: Story = {
  args: {
    note: 'Kept posting links to another site after being asked to stop',
    time: 'Until Jan 3, 2027, 5:00 PM',
    action: <Button size="small">Unban</Button>,
  },
};
