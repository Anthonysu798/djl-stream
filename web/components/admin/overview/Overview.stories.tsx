import { Meta, StoryObj } from '@storybook/nextjs';
import { AdminFixture } from '../shell/AdminFixture';
import { StreamHealthOverview } from '../StreamHealthOverview';
import { Panel } from '../ui/AdminPage';
import { Gauge } from './Gauge';
import { SignalPanel } from './SignalPanel';
import { StreamPreview } from './StreamPreview';
import styles from './monitoring.module.scss';

const meta = {
  title: 'DJL Stream/Admin/Monitoring',
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const verdict = (health?: object | null, online = true, reconnecting = false): Story => ({
  render: () => (
    <AdminFixture online={online} health={health} reconnecting={reconnecting}>
      <Panel>
        <StreamHealthOverview />
      </Panel>
    </AdminFixture>
  ),
});

export const HealthGood = verdict();
export const HealthSomeErrors = verdict({
  healthy: true,
  healthPercentage: 78,
  message: '',
  representation: 100,
});
export const HealthTrouble = verdict({
  healthy: false,
  healthPercentage: 61,
  representation: 100,
  message: 'The CPU usage on your server is over 90%. This may cause buffering for your viewers.',
});
export const HealthWaiting = verdict(null);
export const HealthOffAir = verdict(null, false);
export const HealthReconnecting = verdict(undefined, true, true);

export const Gauges: Story = {
  render: () => (
    <div className={styles.gauges}>
      <Gauge label="CPU" value={42} warning={85} critical={95} status="Fine">
        Room to spare for encoding.
      </Gauge>
      <Gauge label="Memory" value={88} warning={85} critical={95} status="High">
        Close other programs on this computer.
      </Gauge>
      <Gauge label="Disk" value={97} warning={90} critical={97} status="Nearly full">
        A full disk stops the stream.
      </Gauge>
      <Gauge label="Unread" warning={85} critical={95} status="No reading" />
    </div>
  ),
};

export const Signal: Story = {
  render: () => (
    <AdminFixture online>
      <SignalPanel />
    </AdminFixture>
  ),
};

// No server answers here, so this is what shows before the first frame.
export const PreviewWaiting: Story = {
  render: () => (
    <div style={{ maxWidth: 560 }}>
      <StreamPreview />
    </div>
  ),
};
