import { Meta, StoryObj } from '@storybook/nextjs';
import { CopyrightNoticePage } from './CopyrightNoticePage';
import { NoticeSent } from './NoticeSent';

const meta = {
  title: 'DJL Stream/Platform/Copyright notice',
  component: CopyrightNoticePage,
} satisfies Meta<typeof CopyrightNoticePage>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Form: Story = {};

export const Sent: Story = {
  render: () => <NoticeSent reference="CN-7KQ4-M2XD" email="rita@example.com" />,
};
