import { Meta, StoryObj } from '@storybook/nextjs';
import { ConsentScreen } from './ConsentScreen';

const meta = {
  title: 'DJL Stream/Admin/Sign in elsewhere',
  component: ConsentScreen,
  parameters: { layout: 'fullscreen' },
  args: {
    request: {
      clientId: 'https://forum.example.org/',
      redirectUri: 'https://forum.example.org/callback',
      codeChallenge: 'challenge',
      state: 'state',
      me: '',
      site: 'forum.example.org',
    },
    serverName: 'Night Shift Radio',
    serverUrl: 'https://live.nightshift.example',
    onAnswer: () =>
      new Promise((_, reject) => {
        setTimeout(() => reject(new Error('No server in stories')), 700);
      }),
  },
} satisfies Meta<typeof ConsentScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Request: Story = {};
export const NoServerAddress: Story = { args: { serverUrl: '' } };
export const DetailsNotLoaded: Story = {
  args: { serverName: '', serverUrl: undefined, loadFailed: true },
};
export const Invalid: Story = { args: { request: null } };
