import { Meta, StoryObj } from '@storybook/nextjs';
import { DayChart } from './DayChart';

const days = (count: number, valueOf: (index: number) => number) =>
  Array.from({ length: count }, (_, index) => ({
    day: new Date(Date.UTC(2026, 5, 1 + index)).toISOString().slice(0, 10),
    count: valueOf(index),
  }));

const meta = {
  title: 'DJL Stream/Platform/Creator/Day chart',
  component: DayChart,
} satisfies Meta<typeof DayChart>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Viewers: Story = {
  args: {
    label: 'Average viewers per day',
    tone: 'audience',
    days: days(30, index => (index % 3 === 2 ? 0 : 60 + ((index * 31) % 90))),
  },
};

export const ThreeMonths: Story = {
  args: {
    label: 'New followers per day',
    tone: 'followers',
    days: days(90, index => (index * 7) % 11),
  },
};

export const Nothing: Story = {
  args: { label: 'New followers per day', tone: 'followers', days: days(7, () => 0) },
};
