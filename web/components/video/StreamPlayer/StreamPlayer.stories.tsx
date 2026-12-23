import { StoryFn, Meta } from '@storybook/nextjs';
import { Provider } from 'jotai';
import { StreamPlayer } from './StreamPlayer';

const streams = {
  DemoServer: `https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8`,
  RetroStrangeTV: `https://live.retrostrange.com/hls/stream.m3u8`,
  localhost: `http://localhost:8080/hls/stream.m3u8`,
};

const meta = {
  title: 'DJL Stream/Player/Player',
  component: StreamPlayer,
  argTypes: {
    source: {
      options: Object.keys(streams),
      mapping: streams,
      control: {
        type: 'select',
      },
    },
  },
  parameters: {},
} satisfies Meta<typeof StreamPlayer>;

export default meta;

const Template: StoryFn<typeof StreamPlayer> = args => (
  <Provider>
    <StreamPlayer {...args} />
  </Provider>
);

export const LiveDemo = {
  render: Template,

  args: {
    online: true,
    source: 'https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8',
    title: 'Stream title',
  },
};
