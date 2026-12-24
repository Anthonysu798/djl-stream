import { Meta, StoryObj } from '@storybook/nextjs';
import AdminHome from '../../pages/admin/index';
import { AdminFixture } from '../../components/admin/shell/AdminFixture';

// Render smoke for the admin Home page: a story that throws fails the
// Storybook build, catching page-level breakage on every PR. The
// default context has not heard from the server, so it shows the loader.
const meta = {
  title: 'DJL Stream/Admin/Pages/Home',
  component: AdminHome,
} satisfies Meta<typeof AdminHome>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

export const Offline: Story = {
  render: () => (
    <AdminFixture>
      <AdminHome />
    </AdminFixture>
  ),
};

export const OfflineDefaultPassword: Story = {
  render: () => (
    <AdminFixture adminPasswordIsDefault>
      <AdminHome />
    </AdminFixture>
  ),
};

export const OfflinePasswordChanged: Story = {
  render: () => (
    <AdminFixture adminPasswordIsDefault={false}>
      <AdminHome />
    </AdminFixture>
  ),
};

export const Live: Story = {
  render: () => (
    <AdminFixture online>
      <AdminHome />
    </AdminFixture>
  ),
};
