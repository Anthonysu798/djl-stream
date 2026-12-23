import { StoryFn, Meta } from '@storybook/nextjs';
import { BrandMark } from './BrandMark';

const meta = {
  title: 'DJL Stream/Common/Brand Mark',
  component: BrandMark,
  parameters: {},
} satisfies Meta<typeof BrandMark>;

export default meta;

const Template: StoryFn<typeof BrandMark> = args => <BrandMark {...args} />;

export const Mark = {
  render: Template,
  args: { size: 64 },
};

export const WithName = {
  render: Template,
  args: { size: 40, withName: true },
};
