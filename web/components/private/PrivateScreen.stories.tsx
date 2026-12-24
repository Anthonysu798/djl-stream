import { Meta, StoryObj } from '@storybook/nextjs';
import type { PrivateSignInResult } from '../../utils/privateStream';
import { PrivateScreen } from './PrivateScreen';

const answer = (result: PrivateSignInResult) => () =>
  new Promise<PrivateSignInResult>(resolve => {
    setTimeout(() => resolve(result), 700);
  });

const meta = {
  title: 'DJL Stream/Private stream/Password page',
  component: PrivateScreen,
  parameters: { layout: 'fullscreen' },
  args: { serverName: 'The Okafor family', onSubmit: answer('wrong') },
} satisfies Meta<typeof PrivateScreen>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
export const Live: Story = { args: { online: true } };
export const NotLive: Story = { args: { online: false } };
export const TooManyGuesses: Story = { args: { onSubmit: answer('tooMany') } };
export const GuestLinkReplaced: Story = { args: { notice: 'linkEnded' } };
export const EmbeddedAndNotRemembered: Story = {
  args: { notice: 'notRemembered', embedded: true },
};
export const ServerDown: Story = { args: { serverName: '', onSubmit: answer('unreachable') } };
