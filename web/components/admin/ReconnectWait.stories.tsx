import { Meta, StoryObj } from '@storybook/nextjs';
import { ReconnectWait } from './ReconnectWait';
import { AdminFixture } from './shell/AdminFixture';

const meta = {
  title: 'DJL Stream/Admin/Lost connection',
  component: ReconnectWait,
  decorators: [
    Story => (
      <AdminFixture>
        <Story />
      </AdminFixture>
    ),
  ],
} satisfies Meta<typeof ReconnectWait>;

export default meta;

export const Default: StoryObj<typeof meta> = {};
