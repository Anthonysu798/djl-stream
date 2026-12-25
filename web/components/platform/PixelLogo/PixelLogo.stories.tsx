import { Meta, StoryObj } from '@storybook/nextjs';
import { PixelLogo } from './PixelLogo';

const meta = {
  title: 'DJL Stream/Platform/Pixel logo',
  component: PixelLogo,
} satisfies Meta<typeof PixelLogo>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Mark: Story = { args: { height: 28 } };

export const WithName: Story = { args: { height: 21, withName: true } };
