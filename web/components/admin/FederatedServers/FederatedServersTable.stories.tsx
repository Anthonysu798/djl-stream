import { Meta, StoryObj } from '@storybook/nextjs';
import { DirectoryListings } from './DirectoryListings';
import { FederatedServersTable } from './FederatedServersTable';

const noop = async () => {};

const meta = {
  title: 'DJL Stream/Admin/Featured streams/FederatedServersTable',
  component: FederatedServersTable,
  args: { servers: [], loading: false, onRemove: noop, onReorder: noop },
} satisfies Meta<typeof FederatedServersTable>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    servers: [
      {
        id: 1,
        iri: 'https://nightbus.example',
        name: 'nightbus',
        displayName: 'Night Bus FM',
        isOnline: true,
        streamTitle: 'Late show with guests',
        followStatus: 'accepted',
        addedAt: '2026-06-01T12:00:00Z',
      },
      {
        id: 2,
        iri: 'https://slowboat.example',
        name: 'slowboat',
        displayName: 'Slow Boat',
        isOnline: false,
        followStatus: 'pending',
        addedAt: '2026-06-02T12:00:00Z',
      },
    ],
  },
};

export const Loading: Story = { args: { loading: true } };

export const Empty: Story = {};

export const ServersFeaturingYou: Story = {
  render: () => (
    <DirectoryListings
      onRemove={noop}
      onResendApproval={noop}
      directories={[
        {
          link: 'https://music.example/user',
          name: 'Music Studio',
          username: 'music@music.example',
        },
      ]}
    />
  ),
};
