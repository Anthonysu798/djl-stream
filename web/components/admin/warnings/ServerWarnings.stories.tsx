import { Meta, StoryObj } from '@storybook/nextjs';
import { ServerWarning } from '../../../types/server-warning';
import { AdminFixture } from '../shell/AdminFixture';
import { RefusedKeyNote, ServerWarningBanner, ServerWarningList } from './ServerWarnings';

const meta = {
  title: 'DJL Stream/Admin/Warnings',
  parameters: { layout: 'fullscreen' },
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const refused = { address: '203.0.113.7', time: '2026-07-01T18:00:00Z' };

const all: ServerWarning[] = [
  { code: 'ffmpegMissing' },
  { code: 'storageSettings' },
  { code: 'refusedVideo', ...refused },
  { code: 'streamHeld' },
  { code: 'lowDiskSpace', percent: 96, freeBytes: 1.4 * 1024 ** 3 },
  { code: 'playbackTrouble', percent: 61 },
  { code: 'highCpu', percent: 97 },
  { code: 'highMemory', percent: 92 },
  { code: 'refusedStreamKey', ...refused },
];

const banner = (warnings: ServerWarning[]): Story => ({
  render: () => (
    <AdminFixture online warnings={warnings}>
      <ServerWarningBanner />
    </AdminFixture>
  ),
});

export const BannerRefusedBroadcast = banner([all[2]]);
export const BannerStreamHeld = banner([all[3]]);
export const BannerWithMore = banner([all[5], all[6], all[4]]);

export const StreamKeyNote: Story = {
  render: () => (
    <AdminFixture warnings={all}>
      <RefusedKeyNote />
    </AdminFixture>
  ),
};

export const List: Story = {
  render: () => (
    <AdminFixture online warnings={all}>
      <ServerWarningList />
    </AdminFixture>
  ),
};
