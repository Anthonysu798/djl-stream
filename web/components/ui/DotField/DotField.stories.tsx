import { Meta, StoryObj } from '@storybook/nextjs';
import { DotField } from './DotField';

const meta = {
  title: 'DJL Stream/Primitives/Dot field',
  component: DotField,
  decorators: [
    Story => (
      <div style={{ position: 'relative', height: 320 }}>
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof DotField>;

export default meta;
type Story = StoryObj<typeof meta>;

export const FromTop: Story = { args: { origin: 'top' } };
export const FromCenter: Story = { args: { origin: 'center' } };
