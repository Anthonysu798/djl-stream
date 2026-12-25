import { Meta, StoryObj } from '@storybook/nextjs';
import { VideoHealth } from './VideoHealth';

const video = {
  width: 1920,
  height: 1080,
  framerate: 60,
  videoCodec: 'H.264',
  audioCodec: 'AAC',
  videoBitrate: 5980,
  audioBitrate: 160,
  encoder: 'obs-output module (libobs version 32.0.1)',
};

const meta = {
  title: 'DJL Stream/Platform/Creator/Video health',
  component: VideoHealth,
} satisfies Meta<typeof VideoHealth>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Good: Story = { args: { video } };

export const Bad: Story = {
  args: {
    video: { ...video, videoCodec: 'H.265', audioCodec: '', framerate: 17, videoBitrate: 1200 },
  },
};

export const Unknown: Story = {};
