import { Meta, StoryObj } from '@storybook/nextjs';
import { Clock01Icon, PencilEdit02Icon, SecurityCheckIcon } from '@hugeicons/core-free-icons';
import { ChatNotice } from './ChatNotice';

const meta = {
  title: 'DJL Stream/Chat/Messages/Notice',
  component: ChatNotice,
} satisfies Meta<typeof ChatNotice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Quiet: Story = {
  args: { icon: PencilEdit02Icon, children: 'tapehead is now known as Oskar' },
};

export const Warning: Story = {
  args: { icon: Clock01Icon, tone: 'warning', children: 'You can write again in 9:41.' },
};

export const Raised: Story = {
  args: { icon: SecurityCheckIcon, tone: 'raised', children: 'You are now a moderator.' },
};
