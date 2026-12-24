import { Meta, StoryObj } from '@storybook/nextjs';
import { User } from '../../types/chat';
import { BannedIPsTable } from './BannedIPsTable';
import { BanUserButton } from './BanUserButton';
import { ModeratorUserButton } from './ModeratorUserButton';
import { UserActionsDropdown } from './UserActionsDropdown';
import { UserDetailsModal } from './UserDetailsModal';
import { UserPopover } from './UserPopover';

const user: User = {
  id: 'user-1',
  displayName: 'marlow',
  displayColor: 3,
  createdAt: new Date('2026-06-01T12:00:00Z'),
  disabledAt: null,
  previousNames: ['lowmar'],
  nameChangedAt: new Date('2026-06-04T12:00:00Z'),
  scopes: ['MODERATOR'],
  isBot: false,
  authenticated: true,
};

const meta = {
  title: 'DJL Stream/Admin/User moderation',
} satisfies Meta;

export default meta;
type Story = StoryObj;

export const Details: Story = {
  render: () => (
    <UserDetailsModal
      open
      user={user}
      onClose={() => {}}
      connectionInfo={{
        connectedAt: new Date('2026-07-01T18:00:00Z'),
        messageCount: 42,
        userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Firefox/140.0',
      }}
    />
  ),
};

const timedOut: User = {
  ...user,
  scopes: undefined,
  timeoutUntil: new Date(Date.now() + 10 * 60 * 1000).toISOString(),
};

// Counts down, so there is no picture of it to compare.
export const TimedOut: Story = {
  render: () => <UserDetailsModal open user={timedOut} onClose={() => {}} />,
  parameters: { chromatic: { disableSnapshot: true } },
};

export const Row: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 16, alignItems: 'center' }}>
      <UserPopover user={user}>{user.displayName}</UserPopover>
      <UserActionsDropdown user={user} />
    </div>
  ),
};

export const Buttons: Story = {
  render: () => (
    <div style={{ display: 'flex', gap: 8 }}>
      <ModeratorUserButton user={user} />
      <BanUserButton isEnabled user={user} />
      <BanUserButton isEnabled={false} user={user} />
    </div>
  ),
};

export const BannedAddresses: Story = {
  render: () => (
    <BannedIPsTable
      data={[
        {
          ipAddress: '203.0.113.7',
          notes: 'Banned with marlow',
          createdAt: new Date('2026-07-01T18:00:00Z'),
        },
      ]}
    />
  ),
};

export const NoBannedAddresses: Story = { render: () => <BannedIPsTable data={[]} /> };
