import { Input } from 'antd';
import { Meta, StoryObj } from '@storybook/nextjs';
import { AuthPanel } from './AuthPanel';

const meta = {
  title: 'DJL Stream/Modals/Auth panel',
  component: AuthPanel,
  args: {
    authenticated: false,
    displayName: 'marlow',
    description: 'Use your own domain to authenticate.',
    learnTitle: 'What is IndieAuth?',
    learnContent: <p>It lets you identify yourself with a domain you own.</p>,
    children: <Input size="large" placeholder="yoursite.com" aria-label="Your domain" />,
  },
} satisfies Meta<typeof AuthPanel>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Example: Story = {};
export const Authenticated: Story = { args: { authenticated: true } };
export const WithError: Story = {
  args: { errorMessage: 'This address is not valid or does not support IndieAuth.' },
};
