import { Meta, StoryObj } from '@storybook/nextjs';
import { ChatStanding } from './ChatStanding';

const rules = {
  protection: 'medium' as const,
  slowModeSeconds: 10,
  followersOnlyMinutes: 10,
  minAccountAgeMinutes: 1440,
  minLevel: 5,
  allowLinks: false,
  rules: 'Be kind.\nNo spoilers for the set tonight.',
};

const meta = {
  title: 'DJL Stream/Platform/Channel/Chat standing',
  component: ChatStanding,
  args: {
    handle: 'nightowl',
    room: { canChat: true, rules },
    refusal: undefined,
    waitUntil: null,
    isGuest: false,
    onAnnounce: () => undefined,
    follow: { isFollowing: false, busy: false, toggle: async () => undefined },
  },
  decorators: [
    Story => (
      <div style={{ width: 340 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof ChatStanding>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Rules: Story = {};

export const RulesForGuests: Story = {
  args: { isGuest: true, room: { canChat: false, code: 'signed_out', rules } },
};

export const Refused: Story = {
  args: { refusal: { id: '1', type: undefined, timestamp: undefined, code: 'links' } },
};

export const SlowMode: Story = { args: { waitUntil: Date.now() + 60_000 } };

export const FollowersOnly: Story = {
  args: { room: { canChat: false, code: 'followers_only', rules } },
};

export const TimedOut: Story = {
  args: {
    room: {
      canChat: false,
      code: 'banned',
      until: new Date(Date.now() + 600_000).toISOString(),
      rules,
    },
  },
};

export const EmailNotConfirmed: Story = {
  args: { room: { canChat: false, code: 'email_unverified', rules } },
};
