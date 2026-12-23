import { Meta, StoryObj } from '@storybook/nextjs';
import { MainLayout } from './MainLayout';
import { AdminFixture } from './shell/AdminFixture';
import { PageHeader, Panel } from './ui/AdminPage';

// The admin chrome itself: sidebar, top bar, search and footer. Whole-page
// smoke stories render without the layout, so this covers admin navigation.
const meta = {
  title: 'DJL Stream/Admin/Main layout',
  component: MainLayout,
  parameters: { layout: 'fullscreen' },
  args: {
    children: (
      <>
        <PageHeader title="Page title" description="The active admin page renders here." />
        <Panel title="A panel">Page content.</Panel>
      </>
    ),
  },
} satisfies Meta<typeof MainLayout>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Offline: Story = {
  decorators: [
    Story => (
      <AdminFixture>
        <Story />
      </AdminFixture>
    ),
  ],
};

// Federation adds the follower pages and the compose button.
export const OnlineWithFederation: Story = {
  decorators: [
    Story => (
      <AdminFixture online federation>
        <Story />
      </AdminFixture>
    ),
  ],
};
