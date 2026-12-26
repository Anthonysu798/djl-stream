import { Meta, StoryObj } from '@storybook/nextjs';
import { Button } from '../Button/Button';
import { Notice } from './Notice';

const meta = {
  title: 'DJL Stream/Platform/Creator/Notice',
  component: Notice,
} satisfies Meta<typeof Notice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Warning: Story = {
  args: {
    title: 'Confirm your email address first',
    children: 'We sent you a code. You can go live as soon as you have entered it.',
    action: <Button size="small">Enter the code</Button>,
  },
};

export const Neutral: Story = {
  args: {
    tone: 'neutral',
    title: 'The stream has ended',
    children: 'Now stop it in your broadcasting software too.',
  },
};
