import { Meta, StoryObj } from '@storybook/nextjs';
import { RollingNumber } from './RollingNumber';

const meta = {
  title: 'DJL Stream/Primitives/Rolling number',
  component: RollingNumber,
  argTypes: { value: { control: { type: 'number' } } },
} satisfies Meta<typeof RollingNumber>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { value: 1284 } };
export const Percentage: Story = { args: { value: 98.6, decimals: 1, suffix: '%' } };
