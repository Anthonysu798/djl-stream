import { Meta, StoryObj } from '@storybook/nextjs';
import { Button } from '../../Button/Button';
import { LoadFailed, Notice } from './Notice';

const meta = {
  title: 'DJL Stream/Platform/Notice',
  component: Notice,
  args: {
    title: 'Nobody is live right now',
    children: 'Go live yourself, or look at the channels that were live lately.',
    actions: <Button variant="primary">Go live</Button>,
  },
} satisfies Meta<typeof Notice>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Plain: Story = {};

export const WithPicture: Story = { args: { picture: 'talk-shows' } };

export const Failed: Story = {
  render: () => <LoadFailed error={new Error('')} retry={() => undefined} />,
};
