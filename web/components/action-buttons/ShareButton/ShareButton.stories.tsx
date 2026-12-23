import { Meta, StoryObj } from '@storybook/nextjs';
import { ShareButton } from './ShareButton';

const meta = {
  title: 'DJL Stream/Components/Share button',
  component: ShareButton,
} satisfies Meta<typeof ShareButton>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};
