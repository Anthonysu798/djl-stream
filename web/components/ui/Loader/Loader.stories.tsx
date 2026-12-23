import { Meta, StoryObj } from '@storybook/nextjs';
import { Loader } from './Loader';

const meta = {
  title: 'DJL Stream/Primitives/Loader',
  component: Loader,
} satisfies Meta<typeof Loader>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Large: Story = { args: { children: 'Connecting to the stream' } };
export const Inline: Story = { args: { size: 20, state: 'working', children: 'Saving' } };
