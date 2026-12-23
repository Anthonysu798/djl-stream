import { Meta, StoryObj } from '@storybook/nextjs';
import { TimeSeriesChart } from './TimeSeriesChart';
import { Sparkline } from './Sparkline';

const start = new Date('2026-12-20T18:00:00Z').getTime();
const wave = (base: number, swing: number, phase = 0) =>
  Array.from({ length: 48 }, (_, i) => ({
    time: start + i * 5 * 60 * 1000,
    value: Math.round(base + Math.sin(i / 6 + phase) * swing + i * (swing / 24)),
  }));

const meta = {
  title: 'DJL Stream/Admin/Time series chart',
  component: TimeSeriesChart,
} satisfies Meta<typeof TimeSeriesChart>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Audience: Story = {
  args: { series: [{ name: 'Viewers', data: wave(120, 40) }], downloadName: 'viewers' },
};

export const SeveralSeries: Story = {
  args: {
    unit: 'kbps',
    series: [
      { name: 'Fastest', data: wave(5200, 500), color: 'var(--ui-series-2)', fill: 'hatched' },
      { name: 'Median', data: wave(3400, 400, 1), color: 'var(--ui-series-3)', fill: 'dotted' },
      { name: 'Slowest', data: wave(1500, 300, 2), color: 'var(--ui-series-4)', fill: 'none' },
    ],
  },
};

export const NoData: Story = { args: { series: [{ name: 'Viewers', data: [] }] } };

export const Spark: Story = {
  args: { series: [] },
  render: () => <Sparkline values={wave(20, 8).map(p => p.value)} />,
};
