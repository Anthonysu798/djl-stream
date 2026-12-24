import { Meta, StoryObj } from '@storybook/nextjs';
import { AdminFixture } from '../../shell/AdminFixture';
import { PrivateStream } from './PrivateStream';

const settings = { enabled: false, hasPassword: false, showLiveState: false, guestKey: '' };
const on = { ...settings, enabled: true, hasPassword: true };

const meta = {
  title: 'DJL Stream/Admin/Private stream',
  component: PrivateStream,
} satisfies Meta<typeof PrivateStream>;

export default meta;
type Story = StoryObj<typeof meta>;

const withConfig = (config: object): Story => ({
  render: () => (
    <AdminFixture config={config}>
      <PrivateStream />
    </AdminFixture>
  ),
});

export const Public = withConfig({ privateStream: settings });
export const Private = withConfig({ privateStream: on });
export const WithGuestLink = withConfig({
  privateStream: { ...on, showLiveState: true, guestKey: 'Zk3v0Qm8example' },
});
export const VideoServedFromElsewhere = withConfig({
  privateStream: on,
  s3: { enabled: true },
  videoServingEndpoint: 'https://video.example.org',
});
