import { Meta, StoryObj } from '@storybook/nextjs';
import type { SignInResult } from '../../../utils/adminSession';
import { SignInScreen } from './SignInScreen';

const answer = (result: SignInResult) => () =>
  new Promise<SignInResult>(resolve => {
    setTimeout(() => resolve(result), 700);
  });

const meta = {
  title: 'DJL Stream/Admin/Sign in',
  component: SignInScreen,
  parameters: { layout: 'fullscreen' },
  args: {
    serverName: 'Night Shift Radio',
    stream: { online: false, lastDisconnectTime: '2026-01-04T21:30:00Z' },
    onSignedIn: () => {},
    submit: answer({ type: 'wrongPassword' }),
  },
} satisfies Meta<typeof SignInScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const OffAir: Story = {};

export const OnAir: Story = {
  args: {
    stream: {
      online: true,
      streamTitle: 'Late set from the back room',
      lastConnectTime: new Date(Date.now() - 4_460_000).toISOString(),
    },
  },
};

export const NewServer: Story = { args: { stream: { online: false } } };

export const ServerDown: Story = { args: { submit: answer({ type: 'unreachable' }) } };
