import { Meta, StoryObj } from '@storybook/nextjs';
import { LinkedText } from './LinkedText';

const meta = {
  title: 'DJL Stream/Primitives/Linked text',
  component: LinkedText,
} satisfies Meta<typeof LinkedText>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Description: Story = {
  args: {
    children: 'Late sets every Friday. More at https://example.com or hello@example.com.',
  },
};
