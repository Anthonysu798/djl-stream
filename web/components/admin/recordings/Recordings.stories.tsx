import { Meta, StoryObj } from '@storybook/nextjs';
import { Recording, RecordingDisk } from '../../../interfaces/recording';
import { AdminFixture } from '../shell/AdminFixture';
import { RecordingList } from './RecordingList';
import { RecordingSettings } from './RecordingSettings';
import { RecordingSpace } from './RecordingSpace';

const GB = 1024 ** 3;

const recordings: Recording[] = [
  {
    id: '2026-07-01_18-00-04',
    title: 'Sunday room: ambient and dub',
    startTime: '2026-07-01T18:00:04Z',
    durationSeconds: 754,
    sizeBytes: 0.55 * GB,
    state: 'recording',
  },
  {
    id: '2026-06-28_19-02-11_part2',
    title: 'Harbour Sessions, night four',
    startTime: '2026-06-28T20:41:50Z',
    durationSeconds: 4210,
    sizeBytes: 3.1 * GB,
    part: 2,
    state: 'ready',
  },
  {
    id: '2026-06-28_19-02-11',
    title: 'Harbour Sessions, night four',
    startTime: '2026-06-28T19:02:11Z',
    durationSeconds: 5932,
    sizeBytes: 4.4 * GB,
    part: 1,
    state: 'ready',
  },
  {
    id: '2026-06-21_18-30-00',
    title: '',
    startTime: '2026-06-21T18:30:00Z',
    durationSeconds: 0,
    sizeBytes: 0.2 * GB,
    state: 'unfinished',
  },
];

const disk: RecordingDisk = {
  freeBytes: 118 * GB,
  totalBytes: 480 * GB,
  reservedBytes: 2 * GB,
};

const meta = {
  title: 'DJL Stream/Admin/Recordings',
} satisfies Meta;

export default meta;
type Story = StoryObj<typeof meta>;

const page = (
  list: Recording[],
  { space = disk, enabled = true, limitGigabytes = 0, loading = false } = {},
): Story => ({
  render: () => (
    <AdminFixture recordings={{ enabled, limitGigabytes }}>
      <RecordingSettings usedBytes={list.reduce((sum, { sizeBytes }) => sum + sizeBytes, 0)} />
      <RecordingSpace recordings={list} disk={space} />
      <RecordingList recordings={list} loading={loading} onChange={() => {}} />
    </AdminFixture>
  ),
});

export const Default = page(recordings);
export const OverTheLimit = page(recordings.slice(1), { limitGigabytes: 5 });
export const DiskFull = page(recordings.slice(1), { space: { ...disk, freeBytes: 1.6 * GB } });
export const Empty = page([]);
export const TurnedOff = page([], { enabled: false });
export const Loading = page([], { loading: true });
