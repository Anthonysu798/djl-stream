import { Meta, StoryObj } from '@storybook/nextjs';
import { ContentsList } from './ContentsList';

const meta = {
  title: 'DJL Stream/Platform/Contents list',
  component: ContentsList,
  args: {
    label: 'On this page',
    sections: [
      { id: 'age', title: 'Who can use the site' },
      { id: 'account', title: 'Your account' },
      { id: 'measures', title: 'What we do when somebody breaks the rules' },
      { id: 'contact', title: 'Contact' },
    ],
  },
  decorators: [Story => <div style={{ maxWidth: '12rem' }}>{Story()}</div>],
} satisfies Meta<typeof ContentsList>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Reading: Story = { args: { current: 'measures' } };

export const BeforeTheFirstSection: Story = {};
