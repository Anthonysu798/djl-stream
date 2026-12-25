import { Meta, StoryObj } from '@storybook/nextjs';
import { ReconnectingNotice } from './ReconnectingNotice';

const meta = {
  title: 'DJL Stream/Player/Reconnecting',
  component: ReconnectingNotice,
} satisfies Meta<typeof ReconnectingNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

const onVideo = (width: number, isSlowConnection = false): Story => ({
  render: () => (
    <div
      style={{
        display: 'grid',
        width,
        aspectRatio: '16 / 9',
        background: 'linear-gradient(160deg, #6b5a48, #1d2a33)',
      }}
    >
      <ReconnectingNotice isSlowConnection={isSlowConnection} />
    </div>
  ),
});

export const Desktop = onVideo(800);
export const Phone = onVideo(360);
export const SlowConnection = onVideo(800, true);
