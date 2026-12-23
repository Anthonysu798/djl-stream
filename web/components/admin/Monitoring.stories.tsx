import { Meta, StoryObj } from '@storybook/nextjs';
import { useState } from 'react';
import { Button } from 'antd';
import { ClientTable } from './ClientTable';
import { ComposeFederatedPost } from './ComposeFederatedPost';
import { LogTable } from './LogTable';
import { PlaybackClientTable } from './PlaybackClientTable';
import { AdminFixture } from './shell/AdminFixture';
import { Panel } from './ui/AdminPage';

const meta = {
  title: 'DJL Stream/Admin/Tables and feeds',
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const logs = [
  { level: 'info', time: '2026-07-01T18:00:00Z', message: 'Web server is listening on port 8080.' },
  {
    level: 'warning',
    time: '2026-07-01T18:05:12Z',
    message:
      'CPU use is at 96%. Video may stutter for viewers. See https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#troubleshooting',
  },
  { level: 'error', time: '2026-07-01T18:07:45Z', message: 'Unable to connect to the directory.' },
];

const userAgent =
  'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36';

const player = {
  clientID: '1',
  viewerID: '1',
  firstSeen: '2026-07-01T18:00:00Z',
  userAgent,
  geo: { countryCode: 'CA', regionName: 'Ontario', timeZone: '' },
  playback: {
    source: 'client',
    lastUpdate: '2026-07-01T18:07:00Z',
    playerState: 'p',
    measurementStatus: 'ok',
    bandwidthKbps: 18000,
    latencySeconds: 12.4,
    downloadSeconds: 0.3,
    bitrateKbps: 2500,
    errorCount: 0,
  },
};

const players = [
  player,
  { ...player, clientID: '2', viewerID: '2', playback: { ...player.playback, errorCount: 4 } },
  { ...player, clientID: '3', viewerID: '3', userAgent: 'libmpv', geo: null, playback: null },
] as unknown as Parameters<typeof PlaybackClientTable>[0]['data'];

const chatters = [
  {
    clientID: '1',
    connectedAt: '2026-07-01T18:00:00Z',
    messageCount: 14,
    userAgent,
    geo: player.geo,
    user: {
      id: 'a',
      displayName: 'Quiet harbour',
      displayColor: 3,
      createdAt: '2026-06-01T18:00:00Z',
      previousNames: ['Quiet harbour'],
      scopes: [],
    },
  },
] as unknown as Parameters<typeof ClientTable>[0]['data'];

export const Logs: Story = {
  render: () => (
    <Panel flush>
      <LogTable logs={logs} initialPageSize={20} />
    </Panel>
  ),
};

export const LogsEmpty: Story = {
  render: () => (
    <Panel flush>
      <LogTable logs={[]} initialPageSize={20} />
    </Panel>
  ),
};

export const Players: Story = {
  render: () => (
    <Panel flush title="Players watching now">
      <PlaybackClientTable data={players} />
    </Panel>
  ),
};

export const PlayersEmpty: Story = {
  render: () => (
    <Panel flush title="Players watching now">
      <PlaybackClientTable data={[]} />
    </Panel>
  ),
};

export const Chatters: Story = {
  render: () => (
    <Panel flush title="In chat now">
      <ClientTable data={chatters} />
    </Panel>
  ),
};

const Compose = () => {
  const [open, setOpen] = useState(true);
  return (
    <AdminFixture federation>
      <Button onClick={() => setOpen(true)}>Compose post</Button>
      <ComposeFederatedPost open={open} handleClose={() => setOpen(false)} />
    </AdminFixture>
  );
};

export const ComposePost: Story = { render: () => <Compose /> };
